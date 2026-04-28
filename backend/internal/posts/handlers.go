package posts

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"social/internal/server"
)

func PostsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		if _, ok := server.RequireUser(w, r); !ok {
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
	userID, ok := server.RequireUser(w, r)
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
	userID, ok := server.RequireUser(w, r)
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
				if p.IsPrivate && !server.IsFollowing(userID, p.UserID) {
					continue
				}
			case "almost_private":
				if !server.IsFollowing(userID, p.UserID) {
					continue
				}
			case "private":
				var count int
				db.QueryRow("SELECT COUNT(*) FROM post_viewers WHERE post_id = ? AND user_id = ?", p.ID, userID).Scan(&count)
				if count == 0 {
					continue
				}
			default:
				if p.IsPrivate && !server.IsFollowing(userID, p.UserID) {
					continue
				}
			}
		}

		name := p.Username
		if name == "" {
			name = p.FirstName + " " + p.LastName
		}
		media, primaryImage := fetchPostMedia(p.ID, p.Image)

		var likes, dislikes int
		var userLikeType string
		db.QueryRow("SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND like_type = 'like'", p.ID).Scan(&likes)
		db.QueryRow("SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND like_type = 'dislike'", p.ID).Scan(&dislikes)
		if err := db.QueryRow("SELECT like_type FROM post_likes WHERE post_id = ? AND user_id = ?", p.ID, userID).Scan(&userLikeType); err != nil {
			userLikeType = ""
		}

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
	userID, ok := server.RequireUser(w, r)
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

func Mypost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	viewerID, ok := server.RequireUser(w, r)
	if !ok {
		return
	}

	targetIDStr := r.URL.Query().Get("id")
	if targetIDStr == "" {
		targetIDStr = strconv.Itoa(viewerID)
	}

	targetID, err := strconv.Atoi(targetIDStr)
	if err != nil {
		http.Error(w, "Invalid user id", http.StatusBadRequest)
		return
	}

	if targetID != viewerID {
		var isPrivate bool
		row := db.QueryRow("SELECT is_private FROM users WHERE id = ?", targetID)
		if err := row.Scan(&isPrivate); err != nil {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		if isPrivate && !server.IsFollowing(viewerID, targetID) {
			http.Error(w, "This profile is private", http.StatusForbidden)
			return
		}
	}

	rows, err := db.Query(`
		SELECT p.id, p.content, p.image, p.created_at, COALESCE(p.privacy, 'public'),
		       u.id, u.firstName, u.lastName, u.username, u.avatar
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.user_id = ?
		ORDER BY p.created_at DESC
	`, targetID)
	if err != nil {
		http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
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
		}

		if err := rows.Scan(&p.ID, &p.Content, &p.Image, &p.CreatedAt, &p.Privacy, &p.UserID, &p.FirstName, &p.LastName, &p.Username, &p.Avatar); err != nil {
			continue
		}

		if targetID != viewerID {
			switch p.Privacy {
			case "public":
				// visible
			case "almost_private":
				if !server.IsFollowing(viewerID, targetID) {
					continue
				}
			case "private":
				var count int
				db.QueryRow("SELECT COUNT(*) FROM post_viewers WHERE post_id = ? AND user_id = ?", p.ID, viewerID).Scan(&count)
				if count == 0 {
					continue
				}
			}
		}

		name := p.Username
		if name == "" {
			name = p.FirstName + " " + p.LastName
		}

		media, primaryImage := fetchPostMedia(p.ID, p.Image)

		var likes, dislikes int
		var userLikeType string
		db.QueryRow("SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND like_type = 'like'", p.ID).Scan(&likes)
		db.QueryRow("SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND like_type = 'dislike'", p.ID).Scan(&dislikes)
		if err := db.QueryRow("SELECT like_type FROM post_likes WHERE post_id = ? AND user_id = ?", p.ID, viewerID).Scan(&userLikeType); err != nil {
			userLikeType = ""
		}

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
