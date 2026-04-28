package auth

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

	"social/internal/utils"

	"golang.org/x/crypto/bcrypt"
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

func Register(w http.ResponseWriter, r *http.Request) {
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

	_, err = db.Exec(`INSERT INTO users(email,password,firstName,lastName,dob,username,nickname,about,avatar) VALUES(?,?,?,?,?,?,?,?,?)`,
		email, string(hashedPassword), firstName, lastName, dob, usernameLower, nickname, about, avatarPath)
	if err != nil {
		http.Error(w, "Registration failed", 400)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Registered successfully"})
}

func Login(w http.ResponseWriter, r *http.Request) {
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

	token := utils.RandomToken()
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

func Me(w http.ResponseWriter, r *http.Request) {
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

func Logout(w http.ResponseWriter, r *http.Request) {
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
