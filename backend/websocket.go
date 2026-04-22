package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // allow all origins in dev
	},
}

// ==================== Connection Hub ====================

type Client struct {
	UserID int
	Conn   *websocket.Conn
	Send   chan []byte
}

type Hub struct {
	mu      sync.RWMutex
	clients map[int]*Client // userID -> client
}

var hub = &Hub{
	clients: make(map[int]*Client),
}

func (h *Hub) register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	// Close old connection if exists
	if old, ok := h.clients[c.UserID]; ok {
		old.Conn.Close()
	}
	h.clients[c.UserID] = c
}

func (h *Hub) unregister(userID int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c, ok := h.clients[userID]; ok {
		close(c.Send)
		delete(h.clients, userID)
	}
}

func (h *Hub) isOnline(userID int) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.clients[userID]
	return ok
}

func (h *Hub) sendToUser(userID int, msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if c, ok := h.clients[userID]; ok {
		select {
		case c.Send <- msg:
		default:
			// channel full, skip
		}
	}
}

func (h *Hub) sendToGroup(groupID int, msg []byte, excludeUserID int) {
	// Get all accepted group members
	rows, err := db.Query(`SELECT user_id FROM group_members WHERE group_id = ? AND status = 'accepted'`, groupID)
	if err != nil {
		return
	}
	defer rows.Close()

	for rows.Next() {
		var uid int
		rows.Scan(&uid)
		if uid != excludeUserID {
			h.sendToUser(uid, msg)
		}
	}
}

// ==================== WebSocket Handler ====================

type WSMessage struct {
	Type       string `json:"type"` // "group_message", "direct_message"
	GroupID    int    `json:"groupId"`
	ReceiverID int    `json:"receiverId"`
	Content    string `json:"content"`
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromSession(r)
	if err != nil {
		http.Error(w, "Unauthorized", 401)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	client := &Client{
		UserID: userID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}

	hub.register(client)
	log.Printf("WebSocket connected: user %d", userID)

	// Writer goroutine
	go func() {
		defer conn.Close()
		for msg := range client.Send {
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				break
			}
		}
	}()

	// Reader goroutine (runs on this goroutine)
	defer func() {
		hub.unregister(userID)
		conn.Close()
		log.Printf("WebSocket disconnected: user %d", userID)
	}()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var wsMsg WSMessage
		if err := json.Unmarshal(message, &wsMsg); err != nil {
			continue
		}

		switch wsMsg.Type {
		case "group_message":
			handleGroupMessage(userID, wsMsg)
		case "direct_message":
			handleDirectMessage(userID, wsMsg)
		}
	}
}

func handleGroupMessage(userID int, msg WSMessage) {
	if msg.Content == "" || msg.GroupID == 0 {
		return
	}
	if len([]rune(msg.Content)) > 500 {
		return
	}

	// Verify user is accepted member
	var status string
	err := db.QueryRow(`SELECT status FROM group_members WHERE group_id = ? AND user_id = ?`,
		msg.GroupID, userID).Scan(&status)
	if err != nil || status != "accepted" {
		return
	}

	// Save to DB
	result, err := db.Exec(`INSERT INTO group_messages(group_id, user_id, content) VALUES(?, ?, ?)`,
		msg.GroupID, userID, msg.Content)
	if err != nil {
		return
	}
	msgID, _ := result.LastInsertId()

	// Get user info for broadcast
	var firstName, lastName, username, avatar string
	db.QueryRow(`SELECT firstName, lastName, username, avatar FROM users WHERE id = ?`, userID).
		Scan(&firstName, &lastName, &username, &avatar)
	name := username
	if name == "" {
		name = firstName + " " + lastName
	}

	// Broadcast to group
	broadcast, _ := json.Marshal(map[string]interface{}{
		"type":      "group_message",
		"groupId":   msg.GroupID,
		"id":        msgID,
		"content":   msg.Content,
		"userId":    userID,
		"userName":  name,
		"avatar":    avatar,
		"createdAt": time.Now().Format("2006-01-02 15:04:05"),
	})

	hub.sendToGroup(msg.GroupID, broadcast, -1) // send to ALL including sender
}

func handleDirectMessage(userID int, msg WSMessage) {
	if msg.Content == "" || msg.ReceiverID == 0 {
		return
	}

	// Check permission
	if !canDM(userID, msg.ReceiverID) {
		return
	}

	// Save to DB
	result, err := db.Exec(`INSERT INTO direct_messages(sender_id, receiver_id, content) VALUES(?, ?, ?)`,
		userID, msg.ReceiverID, msg.Content)
	if err != nil {
		return
	}
	msgID, _ := result.LastInsertId()

	// Get sender info
	var firstName, lastName, username, avatar string
	db.QueryRow(`SELECT firstName, lastName, username, avatar FROM users WHERE id = ?`, userID).
		Scan(&firstName, &lastName, &username, &avatar)
	name := username
	if name == "" {
		name = firstName + " " + lastName
	}

	payload, _ := json.Marshal(map[string]interface{}{
		"type":       "direct_message",
		"id":         msgID,
		"senderId":   userID,
		"receiverId": msg.ReceiverID,
		"senderName": name,
		"avatar":     avatar,
		"content":    msg.Content,
		"createdAt":  time.Now().Format("2006-01-02 15:04:05"),
	})

	// Send to both sender and receiver
	hub.sendToUser(userID, payload)
	hub.sendToUser(msg.ReceiverID, payload)
}
