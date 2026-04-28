package main

import (
	"log"
	"net/http"

	"social/internal/auth"
	"social/internal/chat"
	"social/internal/follow"
	"social/internal/groups"
	"social/internal/notifications"
	"social/internal/posts"
	"social/internal/profile"
	"social/internal/server"
	"social/internal/users"
	"social/internal/ws"

	dbpkg "social/internal/db"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	database, err := dbpkg.InitDB("./social.db")
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Initialize all packages with the database
	server.Init(database)
	ws.Init(database)
	auth.Init(database)
	users.Init(database)
	profile.Init(database)
	follow.Init(database)
	groups.Init(database)
	posts.Init(database)
	notifications.Init(database)
	chat.Init(database)

	// Auth
	http.HandleFunc("/api/register", auth.Register)
	http.HandleFunc("/api/login", auth.Login)
	http.HandleFunc("/api/me", auth.Me)
	http.HandleFunc("/api/logout", auth.Logout)

	// Posts
	http.HandleFunc("/api/myposts", posts.Mypost)
	http.HandleFunc("/api/posts", posts.PostsHandler)
	http.HandleFunc("/api/comments", posts.CommentsHandler)

	// Likes
	http.HandleFunc("/api/post-like", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" || r.Method == "DELETE" {
			posts.TogglePostLike(w, r)
		} else if r.Method == "GET" {
			posts.GetPostLikesHandler(w, r)
		}
	})
	http.HandleFunc("/api/group-post-like", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" || r.Method == "DELETE" {
			posts.ToggleGroupPostLike(w, r)
		} else if r.Method == "GET" {
			posts.GetGroupPostLikesHandler(w, r)
		}
	})

	// Follow
	http.HandleFunc("/api/follow", follow.FollowUser)
	http.HandleFunc("/api/unfollow", follow.UnfollowUser)
	http.HandleFunc("/api/follow-stats", follow.GetFollowStats)
	http.HandleFunc("/api/follow-status", follow.GetFollowedOrNot)
	http.HandleFunc("/api/my-followers", profile.GetMyFollowers)
	http.HandleFunc("/api/follow-requests", follow.GetFollowRequests)
	http.HandleFunc("/api/follow-request/respond", follow.RespondFollowRequest)
	http.HandleFunc("/api/followers-list", follow.GetFollowersList)
	http.HandleFunc("/api/following-list", follow.GetFollowingList)

	// Users & Profile
	http.HandleFunc("/api/users", users.GetUsers)
	http.HandleFunc("/api/user", users.GetUserByID)
	http.HandleFunc("/api/update-privacy", profile.UpdatePrivacy)
	http.HandleFunc("/api/update-profile", profile.UpdateProfile)
	http.HandleFunc("/api/delete-account", users.DeleteAccount)

	// Groups
	http.HandleFunc("/api/groups", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			groups.CreateGroup(w, r)
		} else if r.Method == "DELETE" {
			groups.DeleteGroup(w, r)
		} else {
			groups.GetGroups(w, r)
		}
	})
	http.HandleFunc("/api/group-detail", groups.GetGroupDetail)
	http.HandleFunc("/api/group-join", groups.RequestJoinGroup)
	http.HandleFunc("/api/group-invite", groups.InviteToGroup)
	http.HandleFunc("/api/group-respond", groups.RespondGroupMembership)
	http.HandleFunc("/api/group-leave", groups.LeaveGroup)
	http.HandleFunc("/api/group-remove-member", groups.RemoveGroupMember)
	http.HandleFunc("/api/group-messages", groups.GetGroupMessages)
	http.HandleFunc("/api/group-events", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			groups.CreateGroupEvent(w, r)
		} else {
			groups.GetGroupEvents(w, r)
		}
	})
	http.HandleFunc("/api/group-event-respond", groups.RespondGroupEvent)
	http.HandleFunc("/api/group-posts", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			groups.CreateGroupPost(w, r)
		} else {
			groups.GetGroupPosts(w, r)
		}
	})
	http.HandleFunc("/api/group-post-comments", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			groups.CreateGroupPostComment(w, r)
		} else {
			groups.GetGroupPostComments(w, r)
		}
	})

	// Notifications
	http.HandleFunc("/api/notifications", notifications.GetNotifications)
	http.HandleFunc("/api/notifications/read", notifications.MarkNotifsRead)

	// Chat
	http.HandleFunc("/api/dm-conversations", chat.GetDMConversations)
	http.HandleFunc("/api/dm-messages", chat.GetDMMessages)
	http.HandleFunc("/api/presence", ws.PresenceHandler)

	// WebSocket
	http.HandleFunc("/ws", ws.WsHandler)

	// Static uploads
	http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

	server.Start()
}
