package ws

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"social/internal/server"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type WSMessage struct {
	Type       string `json:"type"`
	GroupID    int    `json:"groupId"`
	ReceiverID int    `json:"receiverId"`
	Content    string `json:"content"`
}

func WsHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := server.GetUserIDFromSession(r)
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

	HubInstance.Register(client)
	log.Printf("WebSocket connected: user %d", userID)

	go func() {
		defer conn.Close()
		for msg := range client.Send {
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				break
			}
		}
	}()

	defer func() {
		HubInstance.Unregister(userID)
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

func PresenceHandler(w http.ResponseWriter, r *http.Request) {
	if _, ok := server.RequireUser(w, r); !ok {
		return
	}

	userIDStr := r.URL.Query().Get("userId")
	if userIDStr == "" {
		http.Error(w, "userId required", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid userId", http.StatusBadRequest)
		return
	}

	online := HubInstance.IsOnline(userID)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"online": online,
	})
}

func handleGroupMessage(userID int, msg WSMessage) {
	if msg.Content == "" || msg.GroupID == 0 {
		return
	}
	if len([]rune(msg.Content)) > 500 {
		return
	}

	var status string
	err := db.QueryRow(`SELECT status FROM group_members WHERE group_id = ? AND user_id = ?`,
		msg.GroupID, userID).Scan(&status)
	if err != nil || status != "accepted" {
		return
	}

	result, err := db.Exec(`INSERT INTO group_messages(group_id, user_id, content) VALUES(?, ?, ?)`,
		msg.GroupID, userID, msg.Content)
	if err != nil {
		return
	}
	msgID, _ := result.LastInsertId()

	var firstName, lastName, username, avatar string
	db.QueryRow(`SELECT firstName, lastName, username, avatar FROM users WHERE id = ?`, userID).
		Scan(&firstName, &lastName, &username, &avatar)
	name := username
	if name == "" {
		name = firstName + " " + lastName
	}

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

	HubInstance.SendToGroup(msg.GroupID, broadcast, -1)
}

func handleDirectMessage(userID int, msg WSMessage) {
	if msg.Content == "" || msg.ReceiverID == 0 {
		return
	}

	if !canDM(userID, msg.ReceiverID) {
		return
	}

	result, err := db.Exec(`INSERT INTO direct_messages(sender_id, receiver_id, content) VALUES(?, ?, ?)`,
		userID, msg.ReceiverID, msg.Content)
	if err != nil {
		return
	}
	msgID, _ := result.LastInsertId()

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

	HubInstance.SendToUser(userID, payload)
	HubInstance.SendToUser(msg.ReceiverID, payload)
}

func canDM(userA, userB int) bool {
	if server.IsFollowing(userA, userB) || server.IsFollowing(userB, userA) {
		return true
	}
	var isPrivate bool
	db.QueryRow(`SELECT is_private FROM users WHERE id = ?`, userB).Scan(&isPrivate)
	return !isPrivate
}
