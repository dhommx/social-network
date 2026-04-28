package users

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"social/internal/server"
)

var db *sql.DB

func Init(database *sql.DB) {
	db = database
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	if _, ok := server.RequireUser(w, r); !ok {
		return
	}

	rows, err := db.Query(`SELECT id, firstName, lastName, username, nickname, avatar FROM users`)
	if err != nil {
		http.Error(w, "Failed to fetch users", 500)
		return
	}
	defer rows.Close()

	type User struct {
		ID          int    `json:"id"`
		FirstName   string `json:"firstName"`
		LastName    string `json:"lastName"`
		Username    string `json:"username"`
		Nickname    string `json:"nickname"`
		Avatar      string `json:"avatar"`
		IsFollowing bool   `json:"isFollowing"`
	}

	var users []User
	currentUserID, _ := server.GetUserIDFromSession(r)

	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Username, &u.Nickname, &u.Avatar)
		if server.IsSameUser(r, u.ID) {
			continue
		}
		u.IsFollowing = server.IsFollowing(currentUserID, u.ID)
		users = append(users, u)
	}

	json.NewEncoder(w).Encode(users)
}

func GetUserByID(w http.ResponseWriter, r *http.Request) {
	if _, ok := server.RequireUser(w, r); !ok {
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "id required", 400)
		return
	}
	targetID, err := strconv.Atoi(idStr)
	if err != nil || targetID <= 0 {
		http.Error(w, "Invalid id", 400)
		return
	}

	var u struct {
		ID        int    `json:"id"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		Username  string `json:"username"`
		Nickname  string `json:"nickname"`
		About     string `json:"about"`
		Avatar    string `json:"avatar"`
		IsPrivate bool   `json:"isPrivate"`
	}

	row := db.QueryRow(`SELECT id, firstName, lastName, username, nickname, about, avatar, is_private FROM users WHERE id = ?`, targetID)
	if err := row.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Username, &u.Nickname, &u.About, &u.Avatar, &u.IsPrivate); err != nil {
		http.Error(w, "User not found", 404)
		return
	}

	json.NewEncoder(w).Encode(u)
}

func DeleteAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := server.RequireUser(w, r)
	if !ok {
		return
	}

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Failed to delete account", 500)
		return
	}
	defer tx.Rollback()

	type step struct {
		query string
		args  []interface{}
	}

	steps := []step{
		{"DELETE FROM notifications WHERE recipient_id = ? OR actor_id = ?", []interface{}{userID, userID}},
		{"DELETE FROM direct_messages WHERE sender_id = ? OR receiver_id = ?", []interface{}{userID, userID}},
		{"DELETE FROM event_responses WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM event_responses WHERE event_id IN (SELECT id FROM group_events WHERE group_id IN (SELECT id FROM groups_ WHERE creator_id = ?))", []interface{}{userID}},
		{"DELETE FROM group_post_likes WHERE post_id IN (SELECT id FROM group_posts WHERE group_id IN (SELECT id FROM groups_ WHERE creator_id = ?))", []interface{}{userID}},
		{"DELETE FROM group_post_comments WHERE post_id IN (SELECT id FROM group_posts WHERE group_id IN (SELECT id FROM groups_ WHERE creator_id = ?))", []interface{}{userID}},
		{"DELETE FROM group_events WHERE group_id IN (SELECT id FROM groups_ WHERE creator_id = ?)", []interface{}{userID}},
		{"DELETE FROM group_posts WHERE group_id IN (SELECT id FROM groups_ WHERE creator_id = ?)", []interface{}{userID}},
		{"DELETE FROM group_messages WHERE group_id IN (SELECT id FROM groups_ WHERE creator_id = ?)", []interface{}{userID}},
		{"DELETE FROM group_members WHERE group_id IN (SELECT id FROM groups_ WHERE creator_id = ?)", []interface{}{userID}},
		{"DELETE FROM groups_ WHERE creator_id = ?", []interface{}{userID}},
		{"DELETE FROM group_post_likes WHERE post_id IN (SELECT id FROM group_posts WHERE user_id = ?)", []interface{}{userID}},
		{"DELETE FROM group_post_comments WHERE post_id IN (SELECT id FROM group_posts WHERE user_id = ?)", []interface{}{userID}},
		{"DELETE FROM group_post_comments WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM group_post_likes WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM group_posts WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM group_messages WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM group_members WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM follow_requests WHERE follower_id = ? OR following_id = ?", []interface{}{userID, userID}},
		{"DELETE FROM followers WHERE follower_id = ? OR following_id = ?", []interface{}{userID, userID}},
		{"DELETE FROM post_likes WHERE post_id IN (SELECT id FROM posts WHERE user_id = ?)", []interface{}{userID}},
		{"DELETE FROM comments WHERE post_id IN (SELECT id FROM posts WHERE user_id = ?)", []interface{}{userID}},
		{"DELETE FROM post_viewers WHERE post_id IN (SELECT id FROM posts WHERE user_id = ?)", []interface{}{userID}},
		{"DELETE FROM post_media WHERE post_id IN (SELECT id FROM posts WHERE user_id = ?)", []interface{}{userID}},
		{"DELETE FROM posts WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM post_likes WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM comments WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM post_viewers WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM sessions WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM users WHERE id = ?", []interface{}{userID}},
	}

	for _, s := range steps {
		if _, err := tx.Exec(s.query, s.args...); err != nil {
			http.Error(w, "Failed to delete account", 500)
			return
		}
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, "Failed to delete account", 500)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Expires:  time.Now().Add(-time.Hour),
	})

	json.NewEncoder(w).Encode(map[string]string{"message": "Account deleted"})
}
