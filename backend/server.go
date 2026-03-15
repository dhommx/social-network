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
	"strconv"
	"strings"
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
	http.HandleFunc("/api/myposts", Mypost)
	http.HandleFunc("/api/posts", postsHandler)
	http.HandleFunc("/api/comments", commentsHandler)
	http.HandleFunc("/api/follow", followUser)
	http.HandleFunc("/api/unfollow", unfollowUser)
	http.HandleFunc("/api/follow-stats", getFollowStats)
	http.HandleFunc("/api/follow-status", getFollowedOrNot)
	http.HandleFunc("/api/users", getUsers)
	http.HandleFunc("/api/update-privacy", updatePrivacy)
	http.HandleFunc("/api/update-profile", updateProfile)
	http.HandleFunc("/api/my-followers", getMyFollowers)
	http.HandleFunc("/api/follow-requests", getFollowRequests)
	http.HandleFunc("/api/follow-request/respond", respondFollowRequest)

	// Groups
	http.HandleFunc("/api/groups", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			createGroup(w, r)
		} else {
			getGroups(w, r)
		}
	})
	http.HandleFunc("/api/group-detail", getGroupDetail)
	http.HandleFunc("/api/group-join", requestJoinGroup)
	http.HandleFunc("/api/group-invite", inviteToGroup)
	http.HandleFunc("/api/group-respond", respondGroupMembership)
	http.HandleFunc("/api/group-leave", leaveGroup)
	http.HandleFunc("/api/group-messages", getGroupMessages)

	// WebSocket
	http.HandleFunc("/ws", wsHandler)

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

	// Add image column to posts if not exists
	_, err = db.Exec("ALTER TABLE posts ADD COLUMN image TEXT;")
	if err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		log.Fatal("Failed to alter posts table:", err)
	}

	// Add is_private column to users if not exists
	_, err = db.Exec("ALTER TABLE users ADD COLUMN is_private BOOLEAN DEFAULT FALSE;")
	if err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		log.Fatal("Failed to alter users table:", err)
	}

	// Add privacy column to posts if not exists
	_, err = db.Exec("ALTER TABLE posts ADD COLUMN privacy TEXT DEFAULT 'public';")
	if err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		log.Fatal("Failed to alter posts table (privacy):", err)
	}

	// Create post_viewers table if not exists
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS post_viewers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER,
		user_id INTEGER,
		UNIQUE(post_id, user_id),
		FOREIGN KEY (post_id) REFERENCES posts(id),
		FOREIGN KEY (user_id) REFERENCES users(id)
	);`)
	if err != nil {
		log.Fatal("Failed to create post_viewers table:", err)
	}

	// Create follow_requests table if not exists
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS follow_requests (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		follower_id INTEGER,
		following_id INTEGER,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(follower_id, following_id)
	);`)
	if err != nil {
		log.Fatal("Failed to create follow_requests table:", err)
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

func getUserIDFromSession(r *http.Request) (int, error) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return 0, fmt.Errorf("no session cookie found")
	}

	var userID int
	row := db.QueryRow(`
		SELECT user_id FROM sessions 
		WHERE token = ? AND expires > datetime('now')
	`, cookie.Value)

	if err := row.Scan(&userID); err != nil {
		return 0, fmt.Errorf("invalid or expired session")
	}

	return userID, nil
}

// ------------------- Handlers -------------------
// helper that verifies session cookie and returns the user ID or sends 401
func requireUser(w http.ResponseWriter, r *http.Request) (int, bool) {
	userID, err := getUserIDFromSession(r)
	if err != nil {
		http.Error(w, "Unauthorized", 401)
		return 0, false
	}
	return userID, true
}

func isFollowing(followerID, followingID int) bool {
	var count int
	err := db.QueryRow(`SELECT COUNT(*) FROM followers 
	WHERE follower_id = ? AND following_id = ?`, followerID, followingID).Scan(&count)
	if err != nil {
		return false
	}
	return count > 0
}

func isSameUser(r *http.Request, targetID int) bool {
	userID, err := getUserIDFromSession(r)
	if err != nil {
		return false
	}
	return userID == targetID
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}

	rows, err := db.Query(`
		SELECT id, firstName, lastName, avatar
		FROM users
	`)
	if err != nil {
		http.Error(w, "Failed to fetch users", 500)
		return
	}
	defer rows.Close()

	type User struct {
		ID          int    `json:"id"`
		FirstName   string `json:"firstName"`
		LastName    string `json:"lastName"`
		Avatar      string `json:"avatar"`
		IsFollowing bool   `json:"isFollowing"`
	}

	var users []User
	currentUserID, _ := getUserIDFromSession(r)

	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Avatar)
		if isSameUser(r, u.ID) {
			continue // skip user so they dont see themselves in the discover feed
		}
		// Check if current user is following this user
		u.IsFollowing = isFollowing(currentUserID, u.ID)
		users = append(users, u)
	}

	json.NewEncoder(w).Encode(users)
}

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
		IsPrivate bool   `json:"isPrivate"`
	}

	row := db.QueryRow(`
        SELECT users.id, email, firstName, lastName, nickname, about, avatar, dob, is_private
        FROM users
        JOIN sessions ON users.id = sessions.user_id
        WHERE sessions.token = ? AND sessions.expires > datetime('now')
    `, cookie.Value)

	if err := row.Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.Nickname, &u.About, &u.Avatar, &u.DOB, &u.IsPrivate); err != nil {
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

func postsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		// require login for reading feed
		if _, ok := requireUser(w, r); !ok {
			return
		}
		getPosts(w, r)
	} else if r.Method == "POST" {
		createPost(w, r)
	} else {
		http.Error(w, "Method not allowed", 405)
	}
}

func getPosts(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		http.Error(w, "Unauthorized", 401)
		return
	}

	rows, err := db.Query(`
		SELECT p.id, p.content, p.image, p.created_at, COALESCE(p.privacy, 'public'),
		       u.id, u.firstName, u.lastName, u.nickname, u.avatar, u.is_private
		FROM posts p
		JOIN users u ON p.user_id = u.id
		ORDER BY p.created_at DESC
	`)
	if err != nil {
		http.Error(w, "Failed to fetch posts", 500)
		return
	}
	defer rows.Close()

	var posts []map[string]interface{}
	for rows.Next() {
		var p struct {
			ID        int
			Content   string
			Image     string
			CreatedAt string
			Privacy   string
			UserID    int
			FirstName string
			LastName  string
			Nickname  string
			Avatar    string
			IsPrivate bool
		}
		err := rows.Scan(&p.ID, &p.Content, &p.Image, &p.CreatedAt, &p.Privacy,
			&p.UserID, &p.FirstName, &p.LastName, &p.Nickname, &p.Avatar, &p.IsPrivate)
		if err != nil {
			continue
		}

		// Own posts are always visible
		if p.UserID == userID {
			// visible
		} else {
			// Check post-level privacy
			switch p.Privacy {
			case "public":
				// Also check if user profile is private
				if p.IsPrivate && !isFollowing(userID, p.UserID) {
					continue
				}
			case "almost_private":
				// Only followers of the post author can see
				if !isFollowing(userID, p.UserID) {
					continue
				}
			case "private":
				// Only selected viewers can see
				var count int
				db.QueryRow("SELECT COUNT(*) FROM post_viewers WHERE post_id = ? AND user_id = ?", p.ID, userID).Scan(&count)
				if count == 0 {
					continue
				}
			default:
				// Unknown privacy, treat as public
				if p.IsPrivate && !isFollowing(userID, p.UserID) {
					continue
				}
			}
		}

		name := p.FirstName + " " + p.LastName
		if p.Nickname != "" {
			name = p.Nickname
		}
		posts = append(posts, map[string]interface{}{
			"id":        p.ID,
			"content":   p.Content,
			"image":     p.Image,
			"createdAt": p.CreatedAt,
			"privacy":   p.Privacy,
			"author": map[string]interface{}{
				"id":     p.UserID,
				"name":   name,
				"avatar": p.Avatar,
			},
		})
	}

	if posts == nil {
		posts = []map[string]interface{}{}
	}
	json.NewEncoder(w).Encode(posts)
}

func createPost(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	r.ParseMultipartForm(10 << 20) // 10MB max

	content := r.FormValue("content")
	if content == "" {
		http.Error(w, "Content required", 400)
		return
	}

	privacy := r.FormValue("privacy")
	if privacy == "" {
		privacy = "public"
	}
	// Validate privacy value
	if privacy != "public" && privacy != "almost_private" && privacy != "private" {
		http.Error(w, "Invalid privacy value. Must be: public, almost_private, or private", 400)
		return
	}

	selectedViewers := r.FormValue("viewers") // comma-separated user IDs

	imagePath := ""

	file, handler, err := r.FormFile("image")
	if err == nil {
		defer file.Close()

		os.MkdirAll("uploads", os.ModePerm)

		filename := fmt.Sprintf("./uploads/post_%d_%s", time.Now().Unix(), handler.Filename)
		dst, _ := os.Create(filename)
		defer dst.Close()

		io.Copy(dst, file)

		imagePath = filename
	}

	result, err := db.Exec("INSERT INTO posts(user_id, content, image, privacy) VALUES(?, ?, ?, ?)", userID, content, imagePath, privacy)
	if err != nil {
		http.Error(w, "Failed to create post", 500)
		return
	}

	// If privacy is "private", insert selected viewers
	if privacy == "private" && selectedViewers != "" {
		postID, _ := result.LastInsertId()
		viewerIDs := strings.Split(selectedViewers, ",")
		for _, vidStr := range viewerIDs {
			vidStr = strings.TrimSpace(vidStr)
			vid, err := strconv.Atoi(vidStr)
			if err != nil {
				continue
			}
			db.Exec("INSERT OR IGNORE INTO post_viewers(post_id, user_id) VALUES(?, ?)", postID, vid)
		}
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Post created"})
}

func commentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		getComments(w, r)
	} else if r.Method == "POST" {
		createComment(w, r)
	} else {
		http.Error(w, "Method not allowed", 405)
	}
}

func getComments(w http.ResponseWriter, r *http.Request) {
	// only logged-in users may fetch comments
	if _, ok := requireUser(w, r); !ok {
		return
	}

	postID := r.URL.Query().Get("post_id")
	if postID == "" {
		http.Error(w, "post_id required", 400)
		return
	}

	rows, err := db.Query(`
		SELECT c.id, c.content, c.created_at, u.firstName, u.lastName, u.nickname
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC
	`, postID)
	if err != nil {
		http.Error(w, "Failed to fetch comments", 500)
		return
	}
	defer rows.Close()

	var comments []map[string]interface{}
	for rows.Next() {
		var id int
		var content, createdAt, firstName, lastName, nickname string
		err := rows.Scan(&id, &content, &createdAt, &firstName, &lastName, &nickname)
		if err != nil {
			continue
		}
		name := firstName + " " + lastName
		if nickname != "" {
			name = nickname
		}
		comments = append(comments, map[string]interface{}{
			"id":        id,
			"content":   content,
			"createdAt": createdAt,
			"author":    name,
		})
	}

	json.NewEncoder(w).Encode(comments)
}

func createComment(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	var c struct {
		PostID  int    `json:"post_id"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, "Invalid input", 400)
		return
	}

	if c.Content == "" {
		http.Error(w, "Content required", 400)
		return
	}

	_, err := db.Exec("INSERT INTO comments(post_id, user_id, content) VALUES(?, ?, ?)", c.PostID, userID, c.Content)
	if err != nil {
		http.Error(w, "Failed to create comment", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Comment created"})
}

func followUser(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromSession(r)
	if err != nil {
		http.Error(w, "Unauthorized", 401)
		return
	}

	targetIDStr := r.URL.Query().Get("id")
	targetID, err := strconv.Atoi(targetIDStr)
	if err != nil || targetID <= 0 {
		http.Error(w, "Invalid target id", 400)
		return
	}

	if userID == targetID {
		http.Error(w, "Cannot follow yourself", 400)
		return
	}

	var isPrivate bool
	err = db.QueryRow("SELECT is_private FROM users WHERE id = ?", targetID).Scan(&isPrivate)
	if err != nil {
		http.Error(w, "Target user not found", 404)
		return
	}

	if isFollowing(userID, targetID) {
		json.NewEncoder(w).Encode(map[string]interface{}{"message": "Already following", "isFollowing": true, "isRequested": false})
		return
	}

	if !isPrivate {
		_, err = db.Exec(`INSERT OR IGNORE INTO followers (follower_id, following_id) VALUES (?, ?)`, userID, targetID)
		if err != nil {
			http.Error(w, "Failed to follow", 500)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"message": "Followed", "isFollowing": true, "isRequested": false})
		return
	}

	var requestCount int
	err = db.QueryRow(`SELECT COUNT(*) FROM follow_requests WHERE follower_id = ? AND following_id = ?`, userID, targetID).Scan(&requestCount)
	if err != nil {
		http.Error(w, "Failed to check existing follow requests", 500)
		return
	}

	if requestCount > 0 {
		json.NewEncoder(w).Encode(map[string]interface{}{"message": "Follow request already sent", "isFollowing": false, "isRequested": true})
		return
	}

	_, err = db.Exec(`INSERT INTO follow_requests (follower_id, following_id) VALUES (?, ?)`, userID, targetID)
	if err != nil {
		http.Error(w, "Failed to send follow request", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"message": "Follow request sent", "isFollowing": false, "isRequested": true})
}

func unfollowUser(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromSession(r)
	if err != nil {
		http.Error(w, "Unauthorized", 401)
		return
	}

	targetIDStr := r.URL.Query().Get("id")
	targetID, err := strconv.Atoi(targetIDStr)
	if err != nil || targetID <= 0 {
		http.Error(w, "Invalid target id", 400)
		return
	}

	_, err = db.Exec(`DELETE FROM followers WHERE follower_id=? AND following_id=?`, userID, targetID)
	if err != nil {
		http.Error(w, "Failed to unfollow", 500)
		return
	}

	_, err = db.Exec(`DELETE FROM follow_requests WHERE follower_id=? AND following_id=?`, userID, targetID)
	if err != nil {
		http.Error(w, "Failed to cancel follow request", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"message": "Unfollowed", "isFollowing": false, "isRequested": false})
}

func getFollowStats(w http.ResponseWriter, r *http.Request) {
	// require login
	if _, ok := requireUser(w, r); !ok {
		return
	}

	id := r.URL.Query().Get("id")

	var followers int
	var following int

	db.QueryRow(`
		SELECT COUNT(*) FROM followers WHERE following_id=?
	`, id).Scan(&followers)

	db.QueryRow(`
		SELECT COUNT(*) FROM followers WHERE follower_id=?
	`, id).Scan(&following)

	fmt.Println("getFollowStats called for id:", id)
	json.NewEncoder(w).Encode(map[string]int{
		"followers": followers,
		"following": following,
	})
}

func getFollowedOrNot(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromSession(r)
	if err != nil {
		http.Error(w, "Unauthorized", 401)
		return
	}

	targetIDStr := r.URL.Query().Get("id")
	if targetIDStr == "" {
		http.Error(w, "id parameter required", http.StatusBadRequest)
		return
	}

	targetID, err := strconv.Atoi(targetIDStr)
	if err != nil {
		http.Error(w, "Invalid id format", http.StatusBadRequest)
		return
	}

	isFollowingUser := isFollowing(userID, targetID)

	var requestCount int
	err = db.QueryRow(`SELECT COUNT(*) FROM follow_requests WHERE follower_id = ? AND following_id = ?`, userID, targetID).Scan(&requestCount)
	if err != nil {
		http.Error(w, "Failed to check request status", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]bool{
		"isFollowing": isFollowingUser,
		"isRequested": requestCount > 0,
	})
}

func getFollowRequests(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	type Request struct {
		ID        int    `json:"id"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		Nickname  string `json:"nickname"`
		Avatar    string `json:"avatar"`
	}

	rows, err := db.Query(`
		SELECT u.id, u.firstName, u.lastName, u.nickname, u.avatar
		FROM follow_requests fr
		JOIN users u ON fr.follower_id = u.id
		WHERE fr.following_id = ?
	`, userID)
	if err != nil {
		http.Error(w, "Failed to fetch follow requests", 500)
		return
	}
	defer rows.Close()

	var requests []Request
	for rows.Next() {
		var req Request
		rows.Scan(&req.ID, &req.FirstName, &req.LastName, &req.Nickname, &req.Avatar)
		requests = append(requests, req)
	}

	if requests == nil {
		requests = []Request{}
	}
	json.NewEncoder(w).Encode(requests)
}

func respondFollowRequest(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	var req struct {
		FollowerID int    `json:"followerId"`
		Action     string `json:"action"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", 400)
		return
	}

	if req.FollowerID <= 0 || (req.Action != "accept" && req.Action != "reject") {
		http.Error(w, "Invalid request", 400)
		return
	}

	var exists int
	err := db.QueryRow(`SELECT COUNT(*) FROM follow_requests WHERE follower_id = ? AND following_id = ?`, req.FollowerID, userID).Scan(&exists)
	if err != nil {
		http.Error(w, "Failed to read follow request", 500)
		return
	}
	if exists == 0 {
		http.Error(w, "No follow request found", 404)
		return
	}

	if req.Action == "accept" {
		_, err = db.Exec(`INSERT OR IGNORE INTO followers (follower_id, following_id) VALUES (?, ?)`, req.FollowerID, userID)
		if err != nil {
			http.Error(w, "Failed to accept follow request", 500)
			return
		}
	}

	_, err = db.Exec(`DELETE FROM follow_requests WHERE follower_id = ? AND following_id = ?`, req.FollowerID, userID)
	if err != nil {
		http.Error(w, "Failed to remove follow request", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Request processed"})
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

	_, err := db.Exec("UPDATE users SET is_private = ? WHERE id = ?", req.IsPrivate, userID)
	if err != nil {
		http.Error(w, "Failed to update privacy", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Privacy updated"})
}

func updateProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	r.ParseMultipartForm(10 << 20) // 10MB max

	firstName := r.FormValue("firstName")
	lastName := r.FormValue("lastName")
	nickname := r.FormValue("nickname")
	about := r.FormValue("about")
	dob := r.FormValue("dob")

	// Validate required fields
	if firstName == "" || lastName == "" || dob == "" {
		http.Error(w, "First name, last name, and date of birth are required", 400)
		return
	}

	avatarPath := ""

	file, handler, err := r.FormFile("avatar")
	if err == nil {
		defer file.Close()

		os.MkdirAll("uploads", os.ModePerm)

		filename := fmt.Sprintf("./uploads/avatar_%d_%s", time.Now().Unix(), handler.Filename)
		dst, _ := os.Create(filename)
		defer dst.Close()

		io.Copy(dst, file)

		avatarPath = filename[2:] // Remove "./" prefix
	}

	// Update user profile
	query := "UPDATE users SET firstName = ?, lastName = ?, nickname = ?, about = ?, dob = ?"
	args := []interface{}{firstName, lastName, nickname, about, dob}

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

// getMyFollowers returns users who follow the currently logged-in user.
// Used for the "private" post privacy selector.
func getMyFollowers(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	rows, err := db.Query(`
		SELECT u.id, u.firstName, u.lastName, u.nickname, u.avatar
		FROM followers f
		JOIN users u ON f.follower_id = u.id
		WHERE f.following_id = ?
	`, userID)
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
