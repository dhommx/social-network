package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// canDM checks if userA can send a DM to userB:
// at least one must follow the other, or userB has a public profile.
func canDM(userA, userB int) bool {
	if isFollowing(userA, userB) || isFollowing(userB, userA) {
		return true
	}
	var isPrivate bool
	db.QueryRow(`SELECT is_private FROM users WHERE id = ?`, userB).Scan(&isPrivate)
	return !isPrivate
}

// getDMConversations returns the list of users the current user has chatted with,
// plus all users they can DM (followers/following), ordered by last message.
func getDMConversations(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	type Conversation struct {
		UserID      int    `json:"userId"`
		Name        string `json:"name"`
		Username    string `json:"username"`
		Nickname    string `json:"nickname"`
		Avatar      string `json:"avatar"`
		LastMessage string `json:"lastMessage"`
		LastAt      string `json:"lastAt"`
		UnreadCount int    `json:"unreadCount"`
	}

	// People the current user follows or who follow them
	rows, err := db.Query(`
		SELECT DISTINCT u.id, u.firstName, u.lastName, u.username, u.nickname, u.avatar,
			COALESCE(MAX(dm.created_at), '') as lastAt,
			COALESCE(SUM(CASE WHEN dm.receiver_id = ? AND dm.is_read = 0 THEN 1 ELSE 0 END), 0) as unreadCount
		FROM users u
		LEFT JOIN direct_messages dm ON (
			(dm.sender_id = ? AND dm.receiver_id = u.id) OR
			(dm.sender_id = u.id AND dm.receiver_id = ?)
		)
		WHERE u.id != ?
		AND (
			EXISTS (SELECT 1 FROM followers WHERE follower_id = ? AND following_id = u.id)
			OR EXISTS (SELECT 1 FROM followers WHERE follower_id = u.id AND following_id = ?)
			OR u.is_private = 0
		)
		GROUP BY u.id, u.firstName, u.lastName, u.username, u.nickname, u.avatar
		ORDER BY CASE WHEN MAX(dm.created_at) IS NOT NULL THEN 0 ELSE 1 END,
				 MAX(dm.created_at) DESC, u.firstName ASC
	`, userID, userID, userID, userID, userID, userID)
	if err != nil {
		http.Error(w, "DB error", 500)
		return
	}
	defer rows.Close()

	var convs []Conversation
	for rows.Next() {
		var c Conversation
		var firstName, lastName, username, nickname string
		rows.Scan(&c.UserID, &firstName, &lastName, &username, &nickname, &c.Avatar, &c.LastAt, &c.UnreadCount)
		c.Name = firstName + " " + lastName
		c.Username = username
		c.Nickname = nickname

		// Get last message content between these two users
		db.QueryRow(`
			SELECT content FROM direct_messages
			WHERE (sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)
			ORDER BY created_at DESC LIMIT 1
		`, userID, c.UserID, c.UserID, userID).Scan(&c.LastMessage)

		convs = append(convs, c)
	}

	if convs == nil {
		convs = []Conversation{}
	}
	json.NewEncoder(w).Encode(convs)
}

// getDMMessages returns message history between the current user and another user.
func getDMMessages(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	otherID, err := strconv.Atoi(r.URL.Query().Get("userId"))
	if err != nil || otherID == 0 {
		http.Error(w, "Invalid userId", 400)
		return
	}

	type Message struct {
		ID         int    `json:"id"`
		SenderID   int    `json:"senderId"`
		ReceiverID int    `json:"receiverId"`
		Content    string `json:"content"`
		CreatedAt  string `json:"createdAt"`
	}

	rows, err := db.Query(`
		SELECT id, sender_id, receiver_id, content, created_at
		FROM direct_messages
		WHERE (sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)
		ORDER BY created_at ASC
	`, userID, otherID, otherID, userID)
	if err != nil {
		http.Error(w, "DB error", 500)
		return
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var m Message
		rows.Scan(&m.ID, &m.SenderID, &m.ReceiverID, &m.Content, &m.CreatedAt)
		messages = append(messages, m)
	}

	if messages == nil {
		messages = []Message{}
	}

	_, _ = db.Exec(`
		UPDATE direct_messages
		SET is_read = TRUE
		WHERE receiver_id = ? AND sender_id = ? AND is_read = 0
	`, userID, otherID)

	json.NewEncoder(w).Encode(messages)
}
