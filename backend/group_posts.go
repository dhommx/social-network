package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
	"unicode/utf8"
)

type groupPost struct {
	ID           int    `json:"id"`
	GroupID      int    `json:"groupId"`
	Content      string `json:"content"`
	Image        string `json:"image"`
	CreatedAt    string `json:"createdAt"`
	Author       string `json:"author"`
	Avatar       string `json:"avatar"`
	Likes        int    `json:"likes"`
	Dislikes     int    `json:"dislikes"`
	UserLikeType string `json:"userLikeType"`
	CommentCount int    `json:"commentCount"`
}

type groupPostComment struct {
	ID        int    `json:"id"`
	PostID    int    `json:"postId"`
	Content   string `json:"content"`
	Image     string `json:"image"`
	CreatedAt string `json:"createdAt"`
	Author    string `json:"author"`
	Avatar    string `json:"avatar"`
}

func getGroupPosts(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	groupIDStr := r.URL.Query().Get("groupId")
	if groupIDStr == "" {
		http.Error(w, "groupId required", http.StatusBadRequest)
		return
	}
	groupID, err := strconv.Atoi(groupIDStr)
	if err != nil || groupID <= 0 {
		http.Error(w, "Invalid groupId", http.StatusBadRequest)
		return
	}

	var status string
	err = db.QueryRow(`SELECT status FROM group_members WHERE group_id = ? AND user_id = ?`, groupID, userID).Scan(&status)
	if err != nil || status != "accepted" {
		http.Error(w, "Not a member of this group", http.StatusForbidden)
		return
	}

	rows, err := db.Query(`
		SELECT gp.id, gp.group_id, gp.content, COALESCE(gp.image,''), gp.created_at,
		       u.firstName, u.lastName, u.username, u.avatar
		FROM group_posts gp
		JOIN users u ON gp.user_id = u.id
		WHERE gp.group_id = ?
		ORDER BY gp.created_at DESC
	`, groupID)
	if err != nil {
		http.Error(w, "Failed to fetch group posts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []groupPost
	for rows.Next() {
		var p groupPost
		var firstName, lastName, username string
		err := rows.Scan(&p.ID, &p.GroupID, &p.Content, &p.Image, &p.CreatedAt, &firstName, &lastName, &username, &p.Avatar)
		if err != nil {
			continue
		}
		if username != "" {
			p.Author = username
		} else {
			p.Author = firstName + " " + lastName
		}

		// Get like stats
		db.QueryRow("SELECT COUNT(*) FROM group_post_likes WHERE post_id = ? AND like_type = 'like'", p.ID).Scan(&p.Likes)
		db.QueryRow("SELECT COUNT(*) FROM group_post_likes WHERE post_id = ? AND like_type = 'dislike'", p.ID).Scan(&p.Dislikes)
		likeErr := db.QueryRow("SELECT like_type FROM group_post_likes WHERE post_id = ? AND user_id = ?", p.ID, userID).Scan(&p.UserLikeType)
		if likeErr != nil {
			p.UserLikeType = ""
		}

		// Get comment count
		db.QueryRow("SELECT COUNT(*) FROM group_post_comments WHERE post_id = ?", p.ID).Scan(&p.CommentCount)

		posts = append(posts, p)
	}
	if posts == nil {
		posts = []groupPost{}
	}
	json.NewEncoder(w).Encode(posts)
}

func createGroupPost(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	r.ParseMultipartForm(10 << 20)
	groupIDStr := r.FormValue("groupId")
	content := r.FormValue("content")
	if utf8.RuneCountInString(content) > 5000 {
		http.Error(w, "Post content must be 5000 characters or less", http.StatusBadRequest)
		return
	}
	if groupIDStr == "" {
		http.Error(w, "groupId required", http.StatusBadRequest)
		return
	}
	reqGroupID, err := strconv.Atoi(groupIDStr)
	if err != nil || reqGroupID <= 0 {
		http.Error(w, "Invalid groupId", http.StatusBadRequest)
		return
	}

	imagePath := ""
	file, handler, ferr := r.FormFile("image")
	if ferr == nil {
		defer file.Close()
		os.MkdirAll("uploads", os.ModePerm)
		filename := fmt.Sprintf("./uploads/group_post_%d_%s", time.Now().Unix(), handler.Filename)
		dst, _ := os.Create(filename)
		defer dst.Close()
		io.Copy(dst, file)
		imagePath = filename
	}

	if content == "" && imagePath == "" {
		http.Error(w, "content or image required", http.StatusBadRequest)
		return
	}

	var status string
	err = db.QueryRow(`SELECT status FROM group_members WHERE group_id = ? AND user_id = ?`, reqGroupID, userID).Scan(&status)
	if err != nil || status != "accepted" {
		http.Error(w, "Not a member of this group", http.StatusForbidden)
		return
	}

	_, err = db.Exec(`INSERT INTO group_posts(group_id, user_id, content, image) VALUES(?, ?, ?, ?)`, reqGroupID, userID, content, imagePath)
	if err != nil {
		http.Error(w, "Failed to create group post", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Post created"})
}

func getGroupPostComments(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	postIDStr := r.URL.Query().Get("postId")
	if postIDStr == "" {
		http.Error(w, "postId required", http.StatusBadRequest)
		return
	}
	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		http.Error(w, "Invalid postId", http.StatusBadRequest)
		return
	}

	var groupID int
	err = db.QueryRow(`SELECT group_id FROM group_posts WHERE id = ?`, postID).Scan(&groupID)
	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	var status string
	err = db.QueryRow(`SELECT status FROM group_members WHERE group_id = ? AND user_id = ?`, groupID, userID).Scan(&status)
	if err != nil || status != "accepted" {
		http.Error(w, "Not a member of this group", http.StatusForbidden)
		return
	}

	rows, err := db.Query(`
		SELECT gc.id, gc.post_id, gc.content, COALESCE(gc.image,''), gc.created_at,
		       u.firstName, u.lastName, u.username, u.avatar
		FROM group_post_comments gc
		JOIN users u ON gc.user_id = u.id
		WHERE gc.post_id = ?
		ORDER BY gc.created_at ASC
	`, postID)
	if err != nil {
		http.Error(w, "Failed to fetch comments", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var comments []groupPostComment
	for rows.Next() {
		var c groupPostComment
		var firstName, lastName, username string
		rows.Scan(&c.ID, &c.PostID, &c.Content, &c.Image, &c.CreatedAt, &firstName, &lastName, &username, &c.Avatar)
		if username != "" {
			c.Author = username
		} else {
			c.Author = firstName + " " + lastName
		}
		comments = append(comments, c)
	}
	if comments == nil {
		comments = []groupPostComment{}
	}
	json.NewEncoder(w).Encode(comments)
}

func createGroupPostComment(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	r.ParseMultipartForm(10 << 20)
	postIDStr := r.FormValue("postId")
	content := r.FormValue("content")
	if postIDStr == "" {
		http.Error(w, "postId required", http.StatusBadRequest)
		return
	}
	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		http.Error(w, "Invalid postId", http.StatusBadRequest)
		return
	}

	imagePath := ""
	file, handler, ferr := r.FormFile("image")
	if ferr == nil {
		defer file.Close()
		os.MkdirAll("uploads", os.ModePerm)
		filename := fmt.Sprintf("./uploads/group_comment_%d_%s", time.Now().Unix(), handler.Filename)
		dst, _ := os.Create(filename)
		defer dst.Close()
		io.Copy(dst, file)
		imagePath = filename
	}

	if content == "" && imagePath == "" {
		http.Error(w, "content or image required", http.StatusBadRequest)
		return
	}
	if len([]rune(content)) > 200 {
		http.Error(w, "Comment must be 200 characters or less", http.StatusBadRequest)
		return
	}

	var groupID int
	err = db.QueryRow(`SELECT group_id FROM group_posts WHERE id = ?`, postID).Scan(&groupID)
	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	var status string
	err = db.QueryRow(`SELECT status FROM group_members WHERE group_id = ? AND user_id = ?`, groupID, userID).Scan(&status)
	if err != nil || status != "accepted" {
		http.Error(w, "Not a member of this group", http.StatusForbidden)
		return
	}

	_, err = db.Exec(`INSERT INTO group_post_comments(post_id, user_id, content, image) VALUES(?, ?, ?, ?)`, postID, userID, content, imagePath)
	if err != nil {
		http.Error(w, "Failed to add comment", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Comment created"})
}
