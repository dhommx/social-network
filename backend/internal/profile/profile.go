package profile

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"

	"social/internal/server"
)

var db *sql.DB

func Init(database *sql.DB) {
	db = database
}

const maxAvatarFileSize = 5 * 1024 * 1024

func validateAvatarFile(file multipart.File, handler *multipart.FileHeader) error {
	if handler.Size > maxAvatarFileSize {
		return fmt.Errorf("Avatar must be 5 MB or less")
	}
	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	ct := http.DetectContentType(buf[:n])
	switch ct {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
		return nil
	default:
		return fmt.Errorf("Avatar must be a JPG, PNG, GIF, or WebP image")
	}
}

func UpdatePrivacy(w http.ResponseWriter, r *http.Request) {
	userID, ok := server.RequireUser(w, r)
	if !ok {
		return
	}

	var req struct {
		IsPrivate bool `json:"isPrivate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", 400)
		return
	}

	var currentPrivate bool
	err := db.QueryRow("SELECT is_private FROM users WHERE id = ?", userID).Scan(&currentPrivate)
	if err != nil {
		http.Error(w, "Failed to check current privacy", 500)
		return
	}

	_, err = db.Exec("UPDATE users SET is_private = ? WHERE id = ?", req.IsPrivate, userID)
	if err != nil {
		http.Error(w, "Failed to update privacy", 500)
		return
	}

	if currentPrivate && !req.IsPrivate {
		_, err = db.Exec(`INSERT OR IGNORE INTO followers (follower_id, following_id)
		SELECT follower_id, following_id FROM follow_requests WHERE following_id = ?`, userID)
		if err != nil {
			http.Error(w, "Failed to auto-approve pending follow requests", 500)
			return
		}

		_, err = db.Exec("DELETE FROM follow_requests WHERE following_id = ?", userID)
		if err != nil {
			http.Error(w, "Failed to clear pending follow requests", 500)
			return
		}
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Privacy updated"})
}

func UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := server.RequireUser(w, r)
	if !ok {
		return
	}

	r.ParseMultipartForm(10 << 20)

	firstName := r.FormValue("firstName")
	lastName := r.FormValue("lastName")
	username := strings.TrimSpace(r.FormValue("username"))
	nickname := r.FormValue("nickname")
	about := r.FormValue("about")
	dob := r.FormValue("dob")

	if firstName == "" || lastName == "" || dob == "" || username == "" {
		http.Error(w, "First name, last name, username, and date of birth are required", 400)
		return
	}
	if username != strings.ToLower(username) {
		http.Error(w, "Username must be lowercase", 400)
		return
	}
	usernameLower := strings.ToLower(username)

	var exists int
	if nickname != "" {
		db.QueryRow(`SELECT COUNT(1) FROM users WHERE nickname = ? AND id != ?`, nickname, userID).Scan(&exists)
		if exists > 0 {
			http.Error(w, "Nickname is already taken", 400)
			return
		}
	}

	db.QueryRow(`SELECT COUNT(1) FROM users WHERE LOWER(username) = ? AND id != ?`, usernameLower, userID).Scan(&exists)
	if exists > 0 {
		http.Error(w, "Username is already taken", 400)
		return
	}

	avatarPath := ""
	file, handler, err := r.FormFile("avatar")
	if err == nil {
		defer file.Close()
		if valErr := validateAvatarFile(file, handler); valErr != nil {
			http.Error(w, valErr.Error(), 400)
			return
		}
		file.Seek(0, 0)
		os.MkdirAll("uploads", os.ModePerm)
		filename := fmt.Sprintf("./uploads/avatar_%d_%s", time.Now().Unix(), handler.Filename)
		dst, _ := os.Create(filename)
		defer dst.Close()
		io.Copy(dst, file)
		avatarPath = filename[2:]
	}

	query := "UPDATE users SET firstName = ?, lastName = ?, username = ?, nickname = ?, about = ?, dob = ?"
	args := []interface{}{firstName, lastName, usernameLower, nickname, about, dob}

	if avatarPath != "" {
		query += ", avatar = ?"
		args = append(args, avatarPath)
	}

	query += " WHERE id = ?"
	args = append(args, userID)

	_, err = db.Exec(query, args...)
	if err != nil {
		http.Error(w, "Failed to update profile", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Profile updated"})
}

func GetMyFollowers(w http.ResponseWriter, r *http.Request) {
	userID, ok := server.RequireUser(w, r)
	if !ok {
		return
	}

	rows, err := db.Query(`SELECT u.id, u.firstName, u.lastName, u.nickname, u.avatar FROM followers f JOIN users u ON f.follower_id = u.id WHERE f.following_id = ?`, userID)
	if err != nil {
		http.Error(w, "Failed to fetch followers", 500)
		return
	}
	defer rows.Close()

	type Follower struct {
		ID        int    `json:"id"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		Nickname  string `json:"nickname"`
		Avatar    string `json:"avatar"`
	}

	var followers []Follower
	for rows.Next() {
		var f Follower
		rows.Scan(&f.ID, &f.FirstName, &f.LastName, &f.Nickname, &f.Avatar)
		followers = append(followers, f)
	}

	if followers == nil {
		followers = []Follower{}
	}
	json.NewEncoder(w).Encode(followers)
}
