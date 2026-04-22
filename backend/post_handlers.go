package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func postsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		if _, ok := requireUser(w, r); !ok {
			return
		}
		getPosts(w, r)
	} else if r.Method == "POST" {
		createPost(w, r)
	} else if r.Method == "DELETE" {
		deletePost(w, r)
	} else {
		http.Error(w, "Method not allowed", 405)
	}
}

func deletePost(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	postIDStr := r.URL.Query().Get("id")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		http.Error(w, "Invalid post id", 400)
		return
	}

	var ownerID int
	err = db.QueryRow("SELECT user_id FROM posts WHERE id = ?", postID).Scan(&ownerID)
	if err != nil {
		http.Error(w, "Post not found", 404)
		return
	}
	if ownerID != userID {
		http.Error(w, "Forbidden", 403)
		return
	}

	// collect media paths to delete files from disk
	mediaRows, _ := db.Query("SELECT path FROM post_media WHERE post_id = ?", postID)
	var mediaPaths []string
	if mediaRows != nil {
		for mediaRows.Next() {
			var p string
			if mediaRows.Scan(&p) == nil {
				mediaPaths = append(mediaPaths, p)
			}
		}
		mediaRows.Close()
	}

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Failed to delete post", 500)
		return
	}
	tx.Exec("DELETE FROM post_media WHERE post_id = ?", postID)
	tx.Exec("DELETE FROM post_viewers WHERE post_id = ?", postID)
	tx.Exec("DELETE FROM comments WHERE post_id = ?", postID)
	if _, err := tx.Exec("DELETE FROM posts WHERE id = ?", postID); err != nil {
		tx.Rollback()
		http.Error(w, "Failed to delete post", 500)
		return
	}
	if err := tx.Commit(); err != nil {
		http.Error(w, "Failed to delete post", 500)
		return
	}

	for _, p := range mediaPaths {
		os.Remove(p)
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Post deleted"})
}

func getPosts(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		http.Error(w, "Unauthorized", 401)
		return
	}

	rows, err := db.Query(`SELECT p.id, p.content, p.image, p.created_at, COALESCE(p.privacy, 'public'), u.id, u.firstName, u.lastName, u.username, u.avatar, u.is_private FROM posts p JOIN users u ON p.user_id = u.id ORDER BY p.created_at DESC`)
	if err != nil {
		http.Error(w, "Failed to fetch posts", 500)
		return
	}
	defer rows.Close()

	var posts []map[string]interface{}
	for rows.Next() {
		var p struct {
			ID        int
			Content   string
			Image     string
			CreatedAt string
			Privacy   string
			UserID    int
			FirstName string
			LastName  string
			Username  string
			Avatar    string
			IsPrivate bool
		}
		err := rows.Scan(&p.ID, &p.Content, &p.Image, &p.CreatedAt, &p.Privacy, &p.UserID, &p.FirstName, &p.LastName, &p.Username, &p.Avatar, &p.IsPrivate)
		if err != nil {
			continue
		}

		if p.UserID != userID {
			switch p.Privacy {
			case "public":
				if p.IsPrivate && !isFollowing(userID, p.UserID) {
					continue
				}
			case "almost_private":
				if !isFollowing(userID, p.UserID) {
					continue
				}
			case "private":
				var count int
				db.QueryRow("SELECT COUNT(*) FROM post_viewers WHERE post_id = ? AND user_id = ?", p.ID, userID).Scan(&count)
				if count == 0 {
					continue
				}
			default:
				if p.IsPrivate && !isFollowing(userID, p.UserID) {
					continue
				}
			}
		}

		name := p.Username
		if name == "" {
			name = p.FirstName + " " + p.LastName
		}
		media, primaryImage := fetchPostMedia(p.ID, p.Image)

		// Get like stats
		var likes, dislikes int
		var userLikeType string
		db.QueryRow("SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND like_type = 'like'", p.ID).Scan(&likes)
		db.QueryRow("SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND like_type = 'dislike'", p.ID).Scan(&dislikes)
		likeErr := db.QueryRow("SELECT like_type FROM post_likes WHERE post_id = ? AND user_id = ?", p.ID, userID).Scan(&userLikeType)
		if likeErr != nil {
			userLikeType = ""
		}

		// Get comment count
		var commentCount int
		db.QueryRow("SELECT COUNT(*) FROM comments WHERE post_id = ?", p.ID).Scan(&commentCount)

		posts = append(posts, map[string]interface{}{
			"id":        p.ID,
			"content":   p.Content,
			"image":     primaryImage,
			"media":     media,
			"createdAt": p.CreatedAt,
			"privacy":   p.Privacy,
			"author": map[string]interface{}{
				"id":       p.UserID,
				"name":     name,
				"username": p.Username,
				"avatar":   p.Avatar,
			},
			"likes":        likes,
			"dislikes":     dislikes,
			"userLikeType": userLikeType,
			"commentCount": commentCount,
		})
	}

	if posts == nil {
		posts = []map[string]interface{}{}
	}
	json.NewEncoder(w).Encode(posts)
}

func createPost(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	r.ParseMultipartForm(256 << 20)
	content := strings.TrimSpace(r.FormValue("content"))
	if utf8.RuneCountInString(content) > 5000 {
		http.Error(w, "Post content must be 5000 characters or less", 400)
		return
	}
	uploadFiles := collectPostUploadFiles(r)
	if content == "" && len(uploadFiles) == 0 {
		http.Error(w, "Content or media required", 400)
		return
	}

	privacy := r.FormValue("privacy")
	if privacy == "" {
		privacy = "public"
	}
	if privacy != "public" && privacy != "almost_private" && privacy != "private" {
		http.Error(w, "Invalid privacy value. Must be: public, almost_private, or private", 400)
		return
	}

	selectedViewers := r.FormValue("viewers")
	savedMedia, saveErr := savePostMediaFiles(uploadFiles, userID)
	if saveErr != nil {
		http.Error(w, saveErr.Error(), 400)
		return
	}

	imagePath := ""
	for _, m := range savedMedia {
		if m.Type == "image" {
			imagePath = m.Path
			break
		}
	}

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Failed to create post", 500)
		return
	}

	result, err := tx.Exec("INSERT INTO posts(user_id, content, image, privacy) VALUES(?, ?, ?, ?)", userID, content, imagePath, privacy)
	if err != nil {
		tx.Rollback()
		http.Error(w, "Failed to create post", 500)
		return
	}

	postID, _ := result.LastInsertId()
	for idx, m := range savedMedia {
		if _, err := tx.Exec(`INSERT INTO post_media(post_id, path, media_type, width, height, sort_order) VALUES(?, ?, ?, ?, ?, ?)`, postID, m.Path, m.Type, m.Width, m.Height, idx); err != nil {
			tx.Rollback()
			http.Error(w, "Failed to save post media", 500)
			return
		}
	}

	if privacy == "private" && selectedViewers != "" {
		viewerIDs := strings.Split(selectedViewers, ",")
		for _, vidStr := range viewerIDs {
			vidStr = strings.TrimSpace(vidStr)
			vid, err := strconv.Atoi(vidStr)
			if err != nil {
				continue
			}
			if _, err := tx.Exec("INSERT OR IGNORE INTO post_viewers(post_id, user_id) VALUES(?, ?)", postID, vid); err != nil {
				tx.Rollback()
				http.Error(w, "Failed to save post privacy", 500)
				return
			}
		}
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, "Failed to create post", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Post created"})
}

func commentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		getComments(w, r)
	} else if r.Method == "POST" {
		createComment(w, r)
	} else if r.Method == "DELETE" {
		deleteComment(w, r)
	} else {
		http.Error(w, "Method not allowed", 405)
	}
}

func getComments(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}

	postID := r.URL.Query().Get("post_id")
	if postID == "" {
		http.Error(w, "post_id required", 400)
		return
	}

	rows, err := db.Query(`SELECT c.id, c.content, COALESCE(c.image,''), c.created_at, u.firstName, u.lastName, u.username, u.avatar, c.user_id FROM comments c JOIN users u ON c.user_id = u.id WHERE c.post_id = ? ORDER BY c.created_at ASC`, postID)
	if err != nil {
		http.Error(w, "Failed to fetch comments", 500)
		return
	}
	defer rows.Close()

	var comments []map[string]interface{}
	for rows.Next() {
		var id, authorID int
		var content, image, createdAt, firstName, lastName, username, avatar string
		err := rows.Scan(&id, &content, &image, &createdAt, &firstName, &lastName, &username, &avatar, &authorID)
		if err != nil {
			continue
		}
		name := username
		if name == "" {
			name = firstName + " " + lastName
		}
		comments = append(comments, map[string]interface{}{"id": id, "content": content, "image": image, "createdAt": createdAt, "author": name, "authorId": authorID, "avatar": avatar})
	}

	json.NewEncoder(w).Encode(comments)
}

func createComment(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	r.ParseMultipartForm(10 << 20)
	postIDStr := r.FormValue("post_id")
	content := r.FormValue("content")

	if postIDStr == "" {
		http.Error(w, "post_id required", 400)
		return
	}
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		http.Error(w, "Invalid post_id", 400)
		return
	}

	imagePath := ""
	file, handler, ferr := r.FormFile("image")
	if ferr == nil {
		defer file.Close()
		os.MkdirAll("uploads", os.ModePerm)
		filename := fmt.Sprintf("./uploads/comment_%d_%s", time.Now().Unix(), handler.Filename)
		dst, _ := os.Create(filename)
		defer dst.Close()
		io.Copy(dst, file)
		imagePath = filename
	}

	if content == "" && imagePath == "" {
		http.Error(w, "Content or image required", 400)
		return
	}
	if len([]rune(content)) > 200 {
		http.Error(w, "Comment must be 200 characters or less", 400)
		return
	}

	_, err = db.Exec("INSERT INTO comments(post_id, user_id, content, image) VALUES(?, ?, ?, ?)", postID, userID, content, imagePath)
	if err != nil {
		http.Error(w, "Failed to create comment", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Comment created"})
}

func deleteComment(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	commentIDStr := r.URL.Query().Get("id")
	commentID, err := strconv.Atoi(commentIDStr)
	if err != nil || commentID <= 0 {
		http.Error(w, "Invalid comment id", 400)
		return
	}

	var commentUserID, postID int
	var imagePath string
	err = db.QueryRow("SELECT user_id, post_id, COALESCE(image,'') FROM comments WHERE id = ?", commentID).Scan(&commentUserID, &postID, &imagePath)
	if err != nil {
		http.Error(w, "Comment not found", 404)
		return
	}

	if commentUserID != userID {
		var postOwnerID int
		err = db.QueryRow("SELECT user_id FROM posts WHERE id = ?", postID).Scan(&postOwnerID)
		if err != nil || postOwnerID != userID {
			http.Error(w, "Forbidden", 403)
			return
		}
	}

	if _, err = db.Exec("DELETE FROM comments WHERE id = ?", commentID); err != nil {
		http.Error(w, "Failed to delete comment", 500)
		return
	}

	if imagePath != "" {
		os.Remove(imagePath)
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Comment deleted"})
}
