package posts

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"social/internal/server"
)

func CommentsHandler(w http.ResponseWriter, r *http.Request) {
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
	if _, ok := server.RequireUser(w, r); !ok {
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
		if err := rows.Scan(&id, &content, &image, &createdAt, &firstName, &lastName, &username, &avatar, &authorID); err != nil {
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
	userID, ok := server.RequireUser(w, r)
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
	userID, ok := server.RequireUser(w, r)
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
