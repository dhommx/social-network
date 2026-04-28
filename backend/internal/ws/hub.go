package ws

import (
	"database/sql"
	"sync"

	"github.com/gorilla/websocket"
)

var db *sql.DB

func Init(database *sql.DB) {
	db = database
}

type Client struct {
	UserID int
	Conn   *websocket.Conn
	Send   chan []byte
}

type Hub struct {
	mu      sync.RWMutex
	clients map[int]*Client
}

var HubInstance = &Hub{
	clients: make(map[int]*Client),
}

func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if old, ok := h.clients[c.UserID]; ok {
		old.Conn.Close()
	}
	h.clients[c.UserID] = c
}

func (h *Hub) Unregister(userID int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c, ok := h.clients[userID]; ok {
		close(c.Send)
		delete(h.clients, userID)
	}
}

func (h *Hub) IsOnline(userID int) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.clients[userID]
	return ok
}

func (h *Hub) SendToUser(userID int, msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if c, ok := h.clients[userID]; ok {
		select {
		case c.Send <- msg:
		default:
		}
	}
}

func (h *Hub) SendToGroup(groupID int, msg []byte, excludeUserID int) {
	rows, err := db.Query(`SELECT user_id FROM group_members WHERE group_id = ? AND status = 'accepted'`, groupID)
	if err != nil {
		return
	}
	defer rows.Close()

	for rows.Next() {
		var uid int
		rows.Scan(&uid)
		if uid != excludeUserID {
			h.SendToUser(uid, msg)
		}
	}
}
