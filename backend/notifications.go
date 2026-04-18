package main

import (
	"encoding/json"
	"net/http"
	"time"
)

// createNotif saves a notification and pushes it via WS to the recipient.
func createNotif(recipientID, actorID int, notifType, message string, refID int) {
	if recipientID == actorID {
		return // don't notify yourself
	}

	var notifID int64
	err := db.QueryRow(
		`INSERT INTO notifications(recipient_id, actor_id, type, message, ref_id) VALUES(?,?,?,?,?) RETURNING id`,
		recipientID, actorID, notifType, message, refID,
	).Scan(&notifID)
	if err != nil {
		return
	}

	payload, _ := json.Marshal(map[string]interface{}{
		"type":      "notification",
		"id":        notifID,
		"notifType": notifType,
		"message":   message,
		"refId":     refID,
		"createdAt": time.Now().Format("2006-01-02 15:04:05"),
	})
	hub.sendToUser(recipientID, payload)
}

func getNotifications(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	type Notif struct {
		ID        int    `json:"id"`
		Type      string `json:"type"`
		Message   string `json:"message"`
		RefID     int    `json:"refId"`
		IsRead    bool   `json:"isRead"`
		CreatedAt string `json:"createdAt"`
		ActorName string `json:"actorName"`
		ActorAvatar string `json:"actorAvatar"`
	}

	rows, err := db.Query(`
		SELECT n.id, n.type, n.message, n.ref_id, n.is_read, n.created_at,
		       COALESCE(NULLIF(u.nickname,''), u.firstName || ' ' || u.lastName),
		       COALESCE(u.avatar,'')
		FROM notifications n
		JOIN users u ON n.actor_id = u.id
		WHERE n.recipient_id = ?
		ORDER BY n.created_at DESC
		LIMIT 50`, userID)
	if err != nil {
		http.Error(w, "Failed to fetch notifications", 500)
		return
	}
	defer rows.Close()

	var notifs []Notif
	for rows.Next() {
		var n Notif
		rows.Scan(&n.ID, &n.Type, &n.Message, &n.RefID, &n.IsRead, &n.CreatedAt, &n.ActorName, &n.ActorAvatar)
		notifs = append(notifs, n)
	}
	if notifs == nil {
		notifs = []Notif{}
	}
	json.NewEncoder(w).Encode(notifs)
}

func markNotifsRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	db.Exec(`UPDATE notifications SET is_read = TRUE WHERE recipient_id = ?`, userID)
	json.NewEncoder(w).Encode(map[string]string{"message": "ok"})
}
