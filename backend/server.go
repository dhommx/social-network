package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	dbpkg "social/pkg/db"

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
	http.HandleFunc("/api/delete-account", deleteAccount)
	http.HandleFunc("/api/my-followers", getMyFollowers)
	http.HandleFunc("/api/follow-requests", getFollowRequests)
	http.HandleFunc("/api/follow-request/respond", respondFollowRequest)
	http.HandleFunc("/api/followers-list", getFollowersList)
	http.HandleFunc("/api/following-list", getFollowingList)

	// Groups
	http.HandleFunc("/api/groups", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			createGroup(w, r)
		} else if r.Method == "DELETE" {
			deleteGroup(w, r)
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
		origin := os.Getenv("ALLOWED_ORIGIN")
		if origin == "" {
			origin = "http://localhost:5173"
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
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
	db, err = dbpkg.InitDB("./social.db")
	if err != nil {
		log.Fatal("Failed to initialize database with migrations:", err)
	}
}
