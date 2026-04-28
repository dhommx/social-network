package posts

import (
	"encoding/json"
	"net/http"
	"strconv"

	"social/internal/server"
)

func TogglePostLike(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := server.RequireUser(w, r)
	if !ok {
		return
	}

	var req struct {
		PostID int    `json:"post_id"`
		Type   string `json:"type"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if req.Type == "" {
		req.Type = "like"
	}

	if r.Method == http.MethodDelete {
		_, err := db.Exec("DELETE FROM post_likes WHERE post_id = ? AND user_id = ?", req.PostID, userID)
		if err != nil {
			http.Error(w, "Failed to remove like", http.StatusInternalServerError)
			return
		}
	} else {
		_, err := db.Exec(
			"INSERT OR REPLACE INTO post_likes (post_id, user_id, like_type) VALUES (?, ?, ?)",
			req.PostID, userID, req.Type,
		)
		if err != nil {
			http.Error(w, "Failed to add like", http.StatusInternalServerError)
			return
		}
	}

	getPostLikeStats(w, req.PostID, userID)
}

func getPostLikeStats(w http.ResponseWriter, postID, userID int) {
	var stats struct {
		Likes        int    `json:"likes"`
		Dislikes     int    `json:"dislikes"`
		UserLikeType string `json:"user_like_type"`
	}

	db.QueryRow("SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND like_type = 'like'", postID).Scan(&stats.Likes)
	db.QueryRow("SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND like_type = 'dislike'", postID).Scan(&stats.Dislikes)
	if err := db.QueryRow("SELECT like_type FROM post_likes WHERE post_id = ? AND user_id = ?", postID, userID).Scan(&stats.UserLikeType); err != nil {
		stats.UserLikeType = ""
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func GetPostLikesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := server.RequireUser(w, r)
	if !ok {
		return
	}

	postIDStr := r.URL.Query().Get("post_id")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		http.Error(w, "Invalid post id", http.StatusBadRequest)
		return
	}

	getPostLikeStats(w, postID, userID)
}

func ToggleGroupPostLike(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := server.RequireUser(w, r)
	if !ok {
		return
	}

	var req struct {
		PostID int    `json:"post_id"`
		Type   string `json:"type"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if req.Type == "" {
		req.Type = "like"
	}

	if r.Method == http.MethodDelete {
		_, err := db.Exec("DELETE FROM group_post_likes WHERE post_id = ? AND user_id = ?", req.PostID, userID)
		if err != nil {
			http.Error(w, "Failed to remove like", http.StatusInternalServerError)
			return
		}
	} else {
		_, err := db.Exec(
			"INSERT OR REPLACE INTO group_post_likes (post_id, user_id, like_type) VALUES (?, ?, ?)",
			req.PostID, userID, req.Type,
		)
		if err != nil {
			http.Error(w, "Failed to add like", http.StatusInternalServerError)
			return
		}
	}

	getGroupPostLikeStats(w, req.PostID, userID)
}

func getGroupPostLikeStats(w http.ResponseWriter, postID, userID int) {
	var stats struct {
		Likes        int    `json:"likes"`
		Dislikes     int    `json:"dislikes"`
		UserLikeType string `json:"user_like_type"`
	}

	db.QueryRow("SELECT COUNT(*) FROM group_post_likes WHERE post_id = ? AND like_type = 'like'", postID).Scan(&stats.Likes)
	db.QueryRow("SELECT COUNT(*) FROM group_post_likes WHERE post_id = ? AND like_type = 'dislike'", postID).Scan(&stats.Dislikes)
	if err := db.QueryRow("SELECT like_type FROM group_post_likes WHERE post_id = ? AND user_id = ?", postID, userID).Scan(&stats.UserLikeType); err != nil {
		stats.UserLikeType = ""
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func GetGroupPostLikesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := server.RequireUser(w, r)
	if !ok {
		return
	}

	postIDStr := r.URL.Query().Get("post_id")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		http.Error(w, "Invalid post id", http.StatusBadRequest)
		return
	}

	getGroupPostLikeStats(w, postID, userID)
}
