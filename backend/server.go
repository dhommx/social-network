package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"strings"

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
	http.HandleFunc("/api/user", getUserByID)
	http.HandleFunc("/api/update-privacy", updatePrivacy)
	http.HandleFunc("/api/update-profile", updateProfile)
	http.HandleFunc("/api/my-followers", getMyFollowers)
	http.HandleFunc("/api/follow-requests", getFollowRequests)
	http.HandleFunc("/api/follow-request/respond", respondFollowRequest)
	http.HandleFunc("/api/followers-list", getFollowersList)
	http.HandleFunc("/api/following-list", getFollowingList)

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
	http.HandleFunc("/api/group-remove-member", removeGroupMember)
	http.HandleFunc("/api/group-messages", getGroupMessages)
	http.HandleFunc("/api/group-events", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			createGroupEvent(w, r)
		} else {
			getGroupEvents(w, r)
		}
	})
	http.HandleFunc("/api/group-event-respond", respondGroupEvent)
	http.HandleFunc("/api/group-posts", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			createGroupPost(w, r)
		} else {
			getGroupPosts(w, r)
		}
	})
	http.HandleFunc("/api/group-post-comments", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			createGroupPostComment(w, r)
		} else {
			getGroupPostComments(w, r)
		}
	})

	// Likes
	http.HandleFunc("/api/post-like", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" || r.Method == "DELETE" {
			togglePostLike(w, r)
		} else if r.Method == "GET" {
			getPostLikesHandler(w, r)
		}
	})
	http.HandleFunc("/api/group-post-like", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" || r.Method == "DELETE" {
			toggleGroupPostLike(w, r)
		} else if r.Method == "GET" {
			getGroupPostLikesHandler(w, r)
		}
	})

	// Notifications
	http.HandleFunc("/api/notifications", getNotifications)
	http.HandleFunc("/api/notifications/read", markNotifsRead)

	// Direct Messages
	http.HandleFunc("/api/dm-conversations", getDMConversations)
	http.HandleFunc("/api/dm-messages", getDMMessages)
	http.HandleFunc("/api/presence", presenceHandler)

	// WebSocket
	http.HandleFunc("/ws", wsHandler)

	// Serve uploads
	http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", corsMiddleware(http.DefaultServeMux)))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")

		if r.Method == "OPTIONS" {
			return
		}

		next.ServeHTTP(w, r)
	})
}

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

	_, err = db.Exec("ALTER TABLE posts ADD COLUMN image TEXT;")
	if err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		log.Fatal("Failed to alter posts table:", err)
	}

	_, err = db.Exec("ALTER TABLE users ADD COLUMN is_private BOOLEAN DEFAULT FALSE;")
	if err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		log.Fatal("Failed to alter users table:", err)
	}

	_, err = db.Exec("ALTER TABLE posts ADD COLUMN privacy TEXT DEFAULT 'public';")
	if err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		log.Fatal("Failed to alter posts table (privacy):", err)
	}

	_, err = db.Exec("ALTER TABLE comments ADD COLUMN image TEXT DEFAULT '';")
	if err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		log.Fatal("Failed to alter comments table:", err)
	}

	_, err = db.Exec("ALTER TABLE group_posts ADD COLUMN image TEXT DEFAULT '';")
	if err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		log.Fatal("Failed to alter group_posts table:", err)
	}

	_, err = db.Exec("ALTER TABLE group_post_comments ADD COLUMN image TEXT DEFAULT '';")
	if err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		log.Fatal("Failed to alter group_post_comments table:", err)
	}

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

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS post_media (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		path TEXT NOT NULL,
		media_type TEXT NOT NULL,
		width INTEGER DEFAULT 0,
		height INTEGER DEFAULT 0,
		sort_order INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (post_id) REFERENCES posts(id)
	);`)
	if err != nil {
		log.Fatal("Failed to create post_media table:", err)
	}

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

	_, err = db.Exec("ALTER TABLE direct_messages ADD COLUMN is_read BOOLEAN DEFAULT FALSE;")
	if err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		log.Fatal("Failed to alter direct_messages table:", err)
	}
}
