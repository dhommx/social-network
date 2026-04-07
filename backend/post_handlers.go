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
	} else {
		http.Error(w, "Method not allowed", 405)
	}
}

func getPosts(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		http.Error(w, "Unauthorized", 401)
		return
	}

	rows, err := db.Query(`SELECT p.id, p.content, p.image, p.created_at, COALESCE(p.privacy, 'public'), u.id, u.firstName, u.lastName, u.nickname, u.avatar, u.is_private FROM posts p JOIN users u ON p.user_id = u.id ORDER BY p.created_at DESC`)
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
			Nickname  string
			Avatar    string
			IsPrivate bool
		}
		err := rows.Scan(&p.ID, &p.Content, &p.Image, &p.CreatedAt, &p.Privacy, &p.UserID, &p.FirstName, &p.LastName, &p.Nickname, &p.Avatar, &p.IsPrivate)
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

		name := p.FirstName + " " + p.LastName
		if p.Nickname != "" {
			name = p.Nickname
		}
		posts = append(posts, map[string]interface{}{
			"id":        p.ID,
			"content":   p.Content,
			"image":     p.Image,
			"createdAt": p.CreatedAt,
			"privacy":   p.Privacy,
			"author": map[string]interface{}{
				"id":     p.UserID,
				"name":   name,
				"avatar": p.Avatar,
			},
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

	r.ParseMultipartForm(10 << 20)
	content := r.FormValue("content")
	if content == "" {
		http.Error(w, "Content required", 400)
		return
	}
	if utf8.RuneCountInString(content) > 5000 {
		http.Error(w, "Post content must be 5000 characters or less", 400)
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
	imagePath := ""

	file, handler, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		os.MkdirAll("uploads", os.ModePerm)
		filename := fmt.Sprintf("./uploads/post_%d_%s", time.Now().Unix(), handler.Filename)
		dst, _ := os.Create(filename)
		defer dst.Close()
		io.Copy(dst, file)
		imagePath = filename
	}

	result, err := db.Exec("INSERT INTO posts(user_id, content, image, privacy) VALUES(?, ?, ?, ?)", userID, content, imagePath, privacy)
	if err != nil {
		http.Error(w, "Failed to create post", 500)
		return
	}

	if privacy == "private" && selectedViewers != "" {
		postID, _ := result.LastInsertId()
		viewerIDs := strings.Split(selectedViewers, ",")
		for _, vidStr := range viewerIDs {
			vidStr = strings.TrimSpace(vidStr)
			vid, err := strconv.Atoi(vidStr)
			if err != nil {
				continue
			}
			db.Exec("INSERT OR IGNORE INTO post_viewers(post_id, user_id) VALUES(?, ?)", postID, vid)
		}
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Post created"})
}

func commentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		getComments(w, r)
	} else if r.Method == "POST" {
		createComment(w, r)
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

	rows, err := db.Query(`SELECT c.id, c.content, COALESCE(c.image,''), c.created_at, u.firstName, u.lastName, u.nickname FROM comments c JOIN users u ON c.user_id = u.id WHERE c.post_id = ? ORDER BY c.created_at ASC`, postID)
	if err != nil {
		http.Error(w, "Failed to fetch comments", 500)
		return
	}
	defer rows.Close()

	var comments []map[string]interface{}
	for rows.Next() {
		var id int
		var content, image, createdAt, firstName, lastName, nickname string
		err := rows.Scan(&id, &content, &image, &createdAt, &firstName, &lastName, &nickname)
		if err != nil {
			continue
		}
		name := firstName + " " + lastName
		if nickname != "" {
			name = nickname
		}
		comments = append(comments, map[string]interface{}{"id": id, "content": content, "image": image, "createdAt": createdAt, "author": name})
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

	_, err = db.Exec("INSERT INTO comments(post_id, user_id, content, image) VALUES(?, ?, ?, ?)", postID, userID, content, imagePath)
	if err != nil {
		http.Error(w, "Failed to create comment", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Comment created"})
}
