package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"golang.org/x/crypto/bcrypt"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func main() {
	initDB()

	http.HandleFunc("/api/register", register)
	http.HandleFunc("/api/login", login)
	http.HandleFunc("/api/me", me)
	http.HandleFunc("/api/logout", logout)

	// ⭐ SERVE IMAGES
	http.Handle("/uploads/",
		http.StripPrefix("/uploads/",
			http.FileServer(http.Dir("uploads"))))

	log.Println("Server running on http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", corsMiddleware(http.DefaultServeMux)))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")

		if r.Method == "OPTIONS" {
			return
		}

		next.ServeHTTP(w, r)
	})
}

// ------------------- Database -------------------

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./social.db")
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}

	migrate()
}

func migrate() {
	sqlBytes, err := os.ReadFile("migrate.sql")
	if err != nil {
		log.Fatal("Failed to read migration file:", err)
	}

	_, err = db.Exec(string(sqlBytes))
	if err != nil {
		log.Fatal("Failed to execute migration:", err)
	}
}

// ------------------- Helpers -------------------

func randomToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		log.Fatal("Failed to generate token:", err)
	}
	return hex.EncodeToString(b)
}

// ------------------- Handlers -------------------

func register(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(10 << 20) // 10MB max

	email := r.FormValue("email")
	password := r.FormValue("password")
	firstName := r.FormValue("firstName")
	lastName := r.FormValue("lastName")
	dob := r.FormValue("dob")
	nickname := r.FormValue("nickname")
	about := r.FormValue("about")

	if email == "" || password == "" || firstName == "" || lastName == "" || dob == "" {
		http.Error(w, "Missing required fields", 400)
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	avatarPath := ""

	file, handler, err := r.FormFile("avatar")
	if err == nil {
		defer file.Close()

		os.MkdirAll("uploads", os.ModePerm)

filename := fmt.Sprintf("./uploads/%d_%s", time.Now().Unix(), handler.Filename)
		dst, _ := os.Create(filename)
		defer dst.Close()

		io.Copy(dst, file)

		avatarPath = filename
	}

	_, err = db.Exec(`
        INSERT INTO users(email,password,firstName,lastName,dob,nickname,about,avatar)
        VALUES(?,?,?,?,?,?,?,?)`,
		email, string(hashedPassword), firstName, lastName, dob, nickname, about, avatarPath,
	)

	if err != nil {
		http.Error(w, "User already exists", 400)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Registered successfully"})
}

func login(w http.ResponseWriter, r *http.Request) {
	var c struct{ Email, Password string }
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, "Invalid input", 400)
		return
	}

	// Get user from DB
	var userID int
	var dbPassword string
	row := db.QueryRow("SELECT id, password FROM users WHERE email=?", c.Email)
	if err := row.Scan(&userID, &dbPassword); err != nil {
		http.Error(w, "Invalid credentials", 401)
		return
	}

	// Compare password
	if err := bcrypt.CompareHashAndPassword([]byte(dbPassword), []byte(c.Password)); err != nil {
		http.Error(w, "Invalid credentials", 401)
		return
	}

	// Create session
	token := randomToken()
	exp := time.Now().Add(24 * time.Hour)

	_, err := db.Exec("INSERT INTO sessions(token,user_id,expires) VALUES(?,?,?)", token, userID, exp)
	if err != nil {
		http.Error(w, "Failed to create session", 500)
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
        Nickname  string `json:"nickname"`
        About     string `json:"about"`
        Avatar    string `json:"avatar"`
        DOB       string `json:"dob"`
    }

    row := db.QueryRow(`
        SELECT users.id, email, firstName, lastName, nickname, about, avatar, dob
        FROM users
        JOIN sessions ON users.id = sessions.user_id
        WHERE sessions.token = ? AND sessions.expires > datetime('now')
    `, cookie.Value)

    if err := row.Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.Nickname, &u.About, &u.Avatar, &u.DOB); err != nil {
        http.Error(w, "Unauthorized", 401)
        return
    }

    json.NewEncoder(w).Encode(u)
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

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Expires:  time.Now().Add(-time.Hour),
	})

	json.NewEncoder(w).Encode(map[string]string{"message": "Logged out"})
}
