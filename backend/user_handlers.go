package main

import (
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const maxAvatarFileSize = 5 * 1024 * 1024 // 5 MB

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

func getUsers(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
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
	currentUserID, _ := getUserIDFromSession(r)

	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Username, &u.Nickname, &u.Avatar)
		if isSameUser(r, u.ID) {
			continue
		}
		u.IsFollowing = isFollowing(currentUserID, u.ID)
		users = append(users, u)
	}

	json.NewEncoder(w).Encode(users)
}

func register(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(10 << 20)

	email := r.FormValue("email")
	password := r.FormValue("password")
	firstName := r.FormValue("firstName")
	lastName := r.FormValue("lastName")
	dob := r.FormValue("dob")
	username := strings.TrimSpace(r.FormValue("username"))
	nickname := r.FormValue("nickname")
	about := r.FormValue("about")

	if email == "" || password == "" || firstName == "" || lastName == "" || dob == "" || username == "" {
		http.Error(w, "Missing required fields", 400)
		return
	}
	if username != strings.ToLower(username) {
		http.Error(w, "Username must be lowercase", 400)
		return
	}
	var exists int
	db.QueryRow(`SELECT COUNT(1) FROM users WHERE email = ?`, email).Scan(&exists)
	if exists > 0 {
		http.Error(w, "Email is already taken", 400)
		return
	}

	if nickname != "" {
		db.QueryRow(`SELECT COUNT(1) FROM users WHERE nickname = ?`, nickname).Scan(&exists)
		if exists > 0 {
			http.Error(w, "Nickname is already taken", 400)
			return
		}
	}

	usernameLower := strings.ToLower(username)
	db.QueryRow(`SELECT COUNT(1) FROM users WHERE LOWER(username) = ?`, usernameLower).Scan(&exists)
	if exists > 0 {
		http.Error(w, "Username is already taken", 400)
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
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
		filename := fmt.Sprintf("./uploads/%d_%s", time.Now().Unix(), handler.Filename)
		dst, _ := os.Create(filename)
		defer dst.Close()
		io.Copy(dst, file)
		avatarPath = filename
	}

	_, err = db.Exec(`INSERT INTO users(email,password,firstName,lastName,dob,username,nickname,about,avatar) VALUES(?,?,?,?,?,?,?,?,?)`, email, string(hashedPassword), firstName, lastName, dob, usernameLower, nickname, about, avatarPath)
	if err != nil {
		http.Error(w, "Registration failed", 400)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Registered successfully"})
}

func login(w http.ResponseWriter, r *http.Request) {
	var c struct {
		EmailOrNickname string `json:"emailOrNickname"`
		Password        string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	input := strings.TrimSpace(c.EmailOrNickname)
	if input == "" || c.Password == "" {
		http.Error(w, "Email or nickname and password are required", http.StatusBadRequest)
		return
	}

	var userID int
	var dbPassword string

	row := db.QueryRow(
		"SELECT id, password FROM users WHERE email = ? OR LOWER(username) = ? OR nickname = ?",
		input, strings.ToLower(input), input,
	)

	if err := row.Scan(&userID, &dbPassword); err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(dbPassword), []byte(c.Password)); err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	token := randomToken()
	exp := time.Now().Add(24 * time.Hour)

	_, err := db.Exec("DELETE FROM sessions WHERE user_id = ?", userID)
	if err != nil {
		http.Error(w, "Failed to clear old sessions", http.StatusInternalServerError)
		return
	}

	_, err = db.Exec(
		"INSERT INTO sessions(token, user_id, expires) VALUES(?, ?, ?)",
		token, userID, exp.Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		http.Error(w, "Failed to create session", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Expires:  exp,
	})

	json.NewEncoder(w).Encode(map[string]string{"message": "Logged in"})
}

func getUserByID(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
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

func me(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err != nil {
		http.Error(w, "Unauthorized", 401)
		return
	}

	var u struct {
		ID        int    `json:"id"`
		Email     string `json:"email"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		Username  string `json:"username"`
		Nickname  string `json:"nickname"`
		About     string `json:"about"`
		Avatar    string `json:"avatar"`
		DOB       string `json:"dob"`
		IsPrivate bool   `json:"isPrivate"`
	}

	row := db.QueryRow(`SELECT users.id, email, firstName, lastName, username, nickname, about, avatar, dob, is_private FROM users JOIN sessions ON users.id = sessions.user_id WHERE sessions.token = ? AND sessions.expires > datetime('now')`, cookie.Value)
	if err := row.Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.Username, &u.Nickname, &u.About, &u.Avatar, &u.DOB, &u.IsPrivate); err != nil {
		http.Error(w, "Unauthorized", 401)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":        u.ID,
		"email":     u.Email,
		"firstName": u.FirstName,
		"lastName":  u.LastName,
		"username":  u.Username,
		"nickname":  u.Nickname,
		"about":     u.About,
		"avatar":    u.Avatar,
		"dob":       u.DOB,
		"isPrivate": u.IsPrivate,
	})
}

func logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err != nil {
		http.Error(w, "No session", 401)
		return
	}

	_, err = db.Exec("DELETE FROM sessions WHERE token=?", cookie.Value)
	if err != nil {
		http.Error(w, "Failed to logout", 500)
		return
	}

	http.SetCookie(w, &http.Cookie{Name: "session", Value: "", Path: "/", HttpOnly: true, Expires: time.Now().Add(-time.Hour)})
	json.NewEncoder(w).Encode(map[string]string{"message": "Logged out"})
}

func updatePrivacy(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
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

func updateProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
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

func getMyFollowers(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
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

func deleteAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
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
		// Notifications
		{"DELETE FROM notifications WHERE recipient_id = ? OR actor_id = ?", []interface{}{userID, userID}},
		// Direct messages
		{"DELETE FROM direct_messages WHERE sender_id = ? OR receiver_id = ?", []interface{}{userID, userID}},
		// Event responses by this user
		{"DELETE FROM event_responses WHERE user_id = ?", []interface{}{userID}},
		// Owned groups: clean up everything inside them first
		{"DELETE FROM event_responses WHERE event_id IN (SELECT id FROM group_events WHERE group_id IN (SELECT id FROM groups_ WHERE creator_id = ?))", []interface{}{userID}},
		{"DELETE FROM group_post_likes WHERE post_id IN (SELECT id FROM group_posts WHERE group_id IN (SELECT id FROM groups_ WHERE creator_id = ?))", []interface{}{userID}},
		{"DELETE FROM group_post_comments WHERE post_id IN (SELECT id FROM group_posts WHERE group_id IN (SELECT id FROM groups_ WHERE creator_id = ?))", []interface{}{userID}},
		{"DELETE FROM group_events WHERE group_id IN (SELECT id FROM groups_ WHERE creator_id = ?)", []interface{}{userID}},
		{"DELETE FROM group_posts WHERE group_id IN (SELECT id FROM groups_ WHERE creator_id = ?)", []interface{}{userID}},
		{"DELETE FROM group_messages WHERE group_id IN (SELECT id FROM groups_ WHERE creator_id = ?)", []interface{}{userID}},
		{"DELETE FROM group_members WHERE group_id IN (SELECT id FROM groups_ WHERE creator_id = ?)", []interface{}{userID}},
		{"DELETE FROM groups_ WHERE creator_id = ?", []interface{}{userID}},
		// Group content by this user in other groups
		{"DELETE FROM group_post_likes WHERE post_id IN (SELECT id FROM group_posts WHERE user_id = ?)", []interface{}{userID}},
		{"DELETE FROM group_post_comments WHERE post_id IN (SELECT id FROM group_posts WHERE user_id = ?)", []interface{}{userID}},
		{"DELETE FROM group_post_comments WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM group_post_likes WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM group_posts WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM group_messages WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM group_members WHERE user_id = ?", []interface{}{userID}},
		// Follow data
		{"DELETE FROM follow_requests WHERE follower_id = ? OR following_id = ?", []interface{}{userID, userID}},
		{"DELETE FROM followers WHERE follower_id = ? OR following_id = ?", []interface{}{userID, userID}},
		// User's own posts and all related data
		{"DELETE FROM post_likes WHERE post_id IN (SELECT id FROM posts WHERE user_id = ?)", []interface{}{userID}},
		{"DELETE FROM comments WHERE post_id IN (SELECT id FROM posts WHERE user_id = ?)", []interface{}{userID}},
		{"DELETE FROM post_viewers WHERE post_id IN (SELECT id FROM posts WHERE user_id = ?)", []interface{}{userID}},
		{"DELETE FROM post_media WHERE post_id IN (SELECT id FROM posts WHERE user_id = ?)", []interface{}{userID}},
		{"DELETE FROM posts WHERE user_id = ?", []interface{}{userID}},
		// Remaining likes/comments/viewers by this user on other posts
		{"DELETE FROM post_likes WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM comments WHERE user_id = ?", []interface{}{userID}},
		{"DELETE FROM post_viewers WHERE user_id = ?", []interface{}{userID}},
		// Sessions and user row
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
