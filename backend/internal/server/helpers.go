package server

import (
	"database/sql"
	"fmt"
	"net/http"
)

var db *sql.DB

func Init(database *sql.DB) {
	db = database
}

func GetUserIDFromSession(r *http.Request) (int, error) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return 0, fmt.Errorf("no session cookie found")
	}

	var userID int
	row := db.QueryRow(`SELECT user_id FROM sessions WHERE token = ? AND expires > datetime('now')`, cookie.Value)
	if err := row.Scan(&userID); err != nil {
		return 0, fmt.Errorf("invalid or expired session")
	}

	return userID, nil
}

func RequireUser(w http.ResponseWriter, r *http.Request) (int, bool) {
	userID, err := GetUserIDFromSession(r)
	if err != nil {
		http.Error(w, "Unauthorized", 401)
		return 0, false
	}
	return userID, true
}

func IsFollowing(followerID, followingID int) bool {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM followers WHERE follower_id = ? AND following_id = ?`, followerID, followingID).Scan(&count); err != nil {
		return false
	}
	return count > 0
}

func IsSameUser(r *http.Request, targetID int) bool {
	userID, err := GetUserIDFromSession(r)
	if err != nil {
		return false
	}
	return userID == targetID
}
