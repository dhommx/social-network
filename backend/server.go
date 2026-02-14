package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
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
	var u struct {
		Email     string `json:"email"`
		Password  string `json:"password"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		DOB       string `json:"dob"`
	}

	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "Invalid input", 400)
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Failed to hash password", 500)
		return
	}

	_, err = db.Exec(
		"INSERT INTO users(email,password,firstName,lastName,dob) VALUES(?,?,?,?,?)",
		u.Email, string(hashedPassword), u.FirstName, u.LastName, u.DOB,
	)
	if err != nil {
		http.Error(w, "User exists or DB error", 400)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "User registered"})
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

	// Check session
	var u struct {
		ID        int    `json:"id"`
		Email     string `json:"email"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
	}

	row := db.QueryRow(`
		SELECT users.id, email, firstName, lastName
		FROM users
		JOIN sessions ON users.id = sessions.user_id
		WHERE sessions.token = ? AND sessions.expires > datetime('now')
	`, cookie.Value)

	fmt.Println(u.Email)
	if err := row.Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName); err != nil {
		http.Error(w, "Unauthorized", 401)
		return
	}
	fmt.Println(err)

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
