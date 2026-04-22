package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

var allowedBannerColors = map[string]bool{
	"#5865F2": true,
	"#57F287": true,
	"#FEE75C": true,
	"#EB459E": true,
	"#ED4245": true,
	"#3BA55D": true,
	"#FAA61A": true,
	"#5DADE2": true,
	"#9B59B6": true,
	"#1ABC9C": true,
	"#E74C3C": true,
	"#2ECC71": true,
	"#E67E22": true,
	"#16213E": true,
	"#0F3460": true,
	"#533483": true,
}

// --------------------- ////////....................//
// ==================== Group CRUD ====================

func createGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Invalid form data", 400)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	description := strings.TrimSpace(r.FormValue("description"))
	bannerColor := strings.TrimSpace(r.FormValue("bannerColor"))

	if title == "" {
		http.Error(w, "Title is required", 400)
		return
	}
	if len(title) < 3 || len(title) > 100 {
		http.Error(w, "Title must be between 3 and 100 characters", 400)
		return
	}
	if len(description) > 500 {
		http.Error(w, "Description cannot exceed 500 characters", 400)
		return
	}
	if bannerColor == "" {
		bannerColor = "#5865F2"
	}
	if !allowedBannerColors[bannerColor] {
		http.Error(w, "Invalid banner color", 400)
		return
	}

	avatarPath := ""
	file, handler, ferr := r.FormFile("avatar")
	if ferr == nil {
		defer file.Close()
		sniffBuf := make([]byte, 512)
		n, _ := file.Read(sniffBuf)
		sniffedType := http.DetectContentType(sniffBuf[:n])
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			http.Error(w, "Failed to read avatar", 400)
			return
		}
		if sniffedType != "image/jpeg" && sniffedType != "image/png" && sniffedType != "image/webp" {
			http.Error(w, "Avatar must be JPG, PNG, or WebP", 400)
			return
		}
		if handler.Size > 5*1024*1024 {
			http.Error(w, "Avatar must be 5MB or less", 400)
			return
		}
		os.MkdirAll("uploads", os.ModePerm)
		ext := ".jpg"
		if sniffedType == "image/png" {
			ext = ".png"
		} else if sniffedType == "image/webp" {
			ext = ".webp"
		}
		filename := fmt.Sprintf("uploads/group_avatar_%d%s", time.Now().UnixNano(), ext)
		dst, err := os.Create(filename)
		if err != nil {
			http.Error(w, "Failed to save avatar", 500)
			return
		}
		defer dst.Close()
		io.Copy(dst, file)
		avatarPath = filename
	}

	result, err := db.Exec(
		`INSERT INTO groups_(title, description, creator_id, avatar, banner_color) VALUES(?, ?, ?, ?, ?)`,
		title, description, userID, avatarPath, bannerColor,
	)
	if err != nil {
		http.Error(w, "Failed to create group", 500)
		return
	}

	groupID, _ := result.LastInsertId()

	_, err = db.Exec(`INSERT INTO group_members(group_id, user_id, role, status) VALUES(?, ?, 'creator', 'accepted')`,
		groupID, userID)
	if err != nil {
		http.Error(w, "Failed to add creator as member", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Group created",
		"groupId": groupID,
	})
}

func getGroups(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	rows, err := db.Query(`
		SELECT g.id, g.title, g.description, g.creator_id, g.created_at,
		       u.firstName, u.lastName, u.nickname,
		       (SELECT COUNT(*) FROM group_members WHERE group_id = g.id AND status = 'accepted') as member_count,
		       g.avatar, g.banner_color
		FROM groups_ g
		JOIN users u ON g.creator_id = u.id
		ORDER BY g.created_at DESC
	`)
	if err != nil {
		http.Error(w, "Failed to fetch groups", 500)
		return
	}
	defer rows.Close()

	type Group struct {
		ID          int    `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		CreatorID   int    `json:"creatorId"`
		CreatedAt   string `json:"createdAt"`
		CreatorName string `json:"creatorName"`
		MemberCount int    `json:"memberCount"`
		MyRole      string `json:"myRole"`
		Avatar      string `json:"avatar"`
		BannerColor string `json:"bannerColor"`
	}

	var groups []Group
	for rows.Next() {
		var g Group
		var firstName, lastName, nickname string
		rows.Scan(&g.ID, &g.Title, &g.Description, &g.CreatorID, &g.CreatedAt,
			&firstName, &lastName, &nickname, &g.MemberCount, &g.Avatar, &g.BannerColor)
		if g.BannerColor == "" {
			g.BannerColor = "#5865F2"
		}
		if nickname != "" {
			g.CreatorName = nickname
		} else {
			g.CreatorName = firstName + " " + lastName
		}

		// Check current user's membership
		var role, status string
		err := db.QueryRow(`SELECT role, status FROM group_members WHERE group_id = ? AND user_id = ?`,
			g.ID, userID).Scan(&role, &status)
		if err == nil {
			if status == "accepted" {
				g.MyRole = role
			} else {
				g.MyRole = status // "pending" or "invited"
			}
		}

		groups = append(groups, g)
	}

	if groups == nil {
		groups = []Group{}
	}
	json.NewEncoder(w).Encode(groups)
}

func deleteGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	var req struct {
		GroupID int `json:"groupId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", 400)
		return
	}
	if req.GroupID <= 0 {
		http.Error(w, "groupId required", 400)
		return
	}

	var creatorID int
	var avatarPath string
	err := db.QueryRow(`SELECT creator_id, COALESCE(avatar,'') FROM groups_ WHERE id = ?`, req.GroupID).Scan(&creatorID, &avatarPath)
	if err != nil {
		http.Error(w, "Group not found", 404)
		return
	}
	if creatorID != userID {
		http.Error(w, "Only the group creator can delete this group", 403)
		return
	}

	// Collect file paths for cleanup after DB deletion.
	paths := []string{}
	if avatarPath != "" {
		paths = append(paths, avatarPath)
	}
	mediaRows, merr := db.Query(`
		SELECT COALESCE(image,'') FROM group_posts WHERE group_id = ?
		UNION ALL
		SELECT COALESCE(gpc.image,'')
		FROM group_post_comments gpc
		JOIN group_posts gp ON gp.id = gpc.post_id
		WHERE gp.group_id = ?
	`, req.GroupID, req.GroupID)
	if merr == nil {
		defer mediaRows.Close()
		for mediaRows.Next() {
			var path string
			if mediaRows.Scan(&path) == nil && path != "" {
				paths = append(paths, path)
			}
		}
	}

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Failed to delete group", 500)
		return
	}

	if _, err = tx.Exec(`DELETE FROM group_post_likes WHERE post_id IN (SELECT id FROM group_posts WHERE group_id = ?)`, req.GroupID); err != nil {
		tx.Rollback()
		http.Error(w, "Failed to delete group", 500)
		return
	}
	if _, err = tx.Exec(`DELETE FROM group_post_comments WHERE post_id IN (SELECT id FROM group_posts WHERE group_id = ?)`, req.GroupID); err != nil {
		tx.Rollback()
		http.Error(w, "Failed to delete group", 500)
		return
	}
	if _, err = tx.Exec(`DELETE FROM event_responses WHERE event_id IN (SELECT id FROM group_events WHERE group_id = ?)`, req.GroupID); err != nil {
		tx.Rollback()
		http.Error(w, "Failed to delete group", 500)
		return
	}
	if _, err = tx.Exec(`DELETE FROM group_messages WHERE group_id = ?`, req.GroupID); err != nil {
		tx.Rollback()
		http.Error(w, "Failed to delete group", 500)
		return
	}
	if _, err = tx.Exec(`DELETE FROM group_posts WHERE group_id = ?`, req.GroupID); err != nil {
		tx.Rollback()
		http.Error(w, "Failed to delete group", 500)
		return
	}
	if _, err = tx.Exec(`DELETE FROM group_members WHERE group_id = ?`, req.GroupID); err != nil {
		tx.Rollback()
		http.Error(w, "Failed to delete group", 500)
		return
	}
	if _, err = tx.Exec(`DELETE FROM group_events WHERE group_id = ?`, req.GroupID); err != nil {
		tx.Rollback()
		http.Error(w, "Failed to delete group", 500)
		return
	}
	if _, err = tx.Exec(`DELETE FROM notifications WHERE ref_id = ? AND type IN ('group_invite','group_join_request')`, req.GroupID); err != nil {
		tx.Rollback()
		http.Error(w, "Failed to delete group", 500)
		return
	}
	if _, err = tx.Exec(`DELETE FROM groups_ WHERE id = ? AND creator_id = ?`, req.GroupID, userID); err != nil {
		tx.Rollback()
		http.Error(w, "Failed to delete group", 500)
		return
	}

	if err = tx.Commit(); err != nil {
		http.Error(w, "Failed to delete group", 500)
		return
	}

	for _, p := range paths {
		_ = os.Remove(p)
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Group deleted"})
}

func getGroupDetail(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	groupIDStr := r.URL.Query().Get("id")
	if groupIDStr == "" {
		http.Error(w, "id required", 400)
		return
	}
	groupID, _ := strconv.Atoi(groupIDStr)

	// Get group info
	var g struct {
		ID          int    `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		CreatorID   int    `json:"creatorId"`
		CreatedAt   string `json:"createdAt"`
		Avatar      string `json:"avatar"`
		BannerColor string `json:"bannerColor"`
	}
	err := db.QueryRow(`SELECT id, title, description, creator_id, created_at, avatar, banner_color FROM groups_ WHERE id = ?`, groupID).
		Scan(&g.ID, &g.Title, &g.Description, &g.CreatorID, &g.CreatedAt, &g.Avatar, &g.BannerColor)
	if g.BannerColor == "" {
		g.BannerColor = "#5865F2"
	}
	if err != nil {
		http.Error(w, "Group not found", 404)
		return
	}

	// Get members
	memberRows, err := db.Query(`
		SELECT u.id, u.firstName, u.lastName, u.username, u.avatar, gm.role, gm.status
		FROM group_members gm
		JOIN users u ON gm.user_id = u.id
		WHERE gm.group_id = ?
	`, groupID)
	if err != nil {
		http.Error(w, "Failed to fetch members", 500)
		return
	}
	defer memberRows.Close()

	type Member struct {
		ID     int    `json:"id"`
		Name   string `json:"name"`
		Avatar string `json:"avatar"`
		Role   string `json:"role"`
		Status string `json:"status"`
	}

	var members []Member
	myRole := ""
	for memberRows.Next() {
		var m Member
		var firstName, lastName, username string
		memberRows.Scan(&m.ID, &firstName, &lastName, &username, &m.Avatar, &m.Role, &m.Status)
		if username != "" {
			m.Name = username
		} else {
			m.Name = firstName + " " + lastName
		}
		if m.ID == userID && m.Status == "accepted" {
			myRole = m.Role
		}
		members = append(members, m)
	}
	if members == nil {
		members = []Member{}
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"group":   g,
		"members": members,
		"myRole":  myRole,
		"userId":  userID,
	})
}

// ==================== Group Membership ====================

func requestJoinGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	var req struct {
		GroupID int `json:"groupId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", 400)
		return
	}

	// Check not already a member
	var count int
	db.QueryRow(`SELECT COUNT(*) FROM group_members WHERE group_id = ? AND user_id = ?`, req.GroupID, userID).Scan(&count)
	if count > 0 {
		http.Error(w, "Already a member or request pending", 400)
		return
	}

	_, err := db.Exec(`INSERT INTO group_members(group_id, user_id, role, status) VALUES(?, ?, 'member', 'pending')`,
		req.GroupID, userID)
	if err != nil {
		http.Error(w, "Failed to request join", 500)
		return
	}

	// Notify group creator
	var creatorID int
	var groupTitle, actorName string
	db.QueryRow(`SELECT creator_id, title FROM groups_ WHERE id = ?`, req.GroupID).Scan(&creatorID, &groupTitle)
	db.QueryRow(`SELECT COALESCE(NULLIF(nickname,''), firstName || ' ' || lastName) FROM users WHERE id = ?`, userID).Scan(&actorName)
	createNotif(creatorID, userID, "group_join_request", actorName+" wants to join "+groupTitle, req.GroupID)

	json.NewEncoder(w).Encode(map[string]string{"message": "Join request sent"})
}

func inviteToGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	var req struct {
		GroupID  int `json:"groupId"`
		TargetID int `json:"targetId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", 400)
		return
	}

	// Check inviter is a member
	var status string
	err := db.QueryRow(`SELECT status FROM group_members WHERE group_id = ? AND user_id = ?`,
		req.GroupID, userID).Scan(&status)
	if err != nil || status != "accepted" {
		http.Error(w, "You must be a member to invite others", 403)
		return
	}

	// Check target not already member
	var count int
	db.QueryRow(`SELECT COUNT(*) FROM group_members WHERE group_id = ? AND user_id = ?`, req.GroupID, req.TargetID).Scan(&count)
	if count > 0 {
		http.Error(w, "User already invited or a member", 400)
		return
	}

	_, err = db.Exec(`INSERT INTO group_members(group_id, user_id, role, status) VALUES(?, ?, 'member', 'invited')`,
		req.GroupID, req.TargetID)
	if err != nil {
		http.Error(w, "Failed to invite", 500)
		return
	}

	// Notify invited user
	var groupTitle2, inviterName string
	db.QueryRow(`SELECT title FROM groups_ WHERE id = ?`, req.GroupID).Scan(&groupTitle2)
	db.QueryRow(`SELECT COALESCE(NULLIF(nickname,''), firstName || ' ' || lastName) FROM users WHERE id = ?`, userID).Scan(&inviterName)
	createNotif(req.TargetID, userID, "group_invite", inviterName+" invited you to join "+groupTitle2, req.GroupID)

	json.NewEncoder(w).Encode(map[string]string{"message": "Invitation sent"})
}

func respondGroupMembership(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	var req struct {
		GroupID  int    `json:"groupId"`
		TargetID int    `json:"targetId"`
		Action   string `json:"action"` // "accept" or "decline"
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", 400)
		return
	}

	if req.Action == "accept" {
		// If targetID == userID, this user is accepting their own invitation
		if req.TargetID == userID {
			_, err := db.Exec(`UPDATE group_members SET status = 'accepted' WHERE group_id = ? AND user_id = ? AND status = 'invited'`,
				req.GroupID, userID)
			if err != nil {
				http.Error(w, "Failed to accept invitation", 500)
				return
			}
		} else {
			// Creator accepting someone's join request
			var creatorID int
			db.QueryRow(`SELECT creator_id FROM groups_ WHERE id = ?`, req.GroupID).Scan(&creatorID)
			if creatorID != userID {
				http.Error(w, "Only the group creator can accept join requests", 403)
				return
			}
			_, err := db.Exec(`UPDATE group_members SET status = 'accepted' WHERE group_id = ? AND user_id = ? AND status = 'pending'`,
				req.GroupID, req.TargetID)
			if err != nil {
				http.Error(w, "Failed to accept request", 500)
				return
			}
			// Notify the accepted user in real-time
			import_json, _ := json.Marshal(map[string]interface{}{
				"type":    "group_membership_update",
				"groupId": req.GroupID,
			})
			hub.sendToUser(req.TargetID, import_json)
		}
		json.NewEncoder(w).Encode(map[string]string{"message": "Accepted"})
	} else {
		// Decline: remove the membership row
		if req.TargetID == userID {
			db.Exec(`DELETE FROM group_members WHERE group_id = ? AND user_id = ? AND status IN ('invited','pending')`, req.GroupID, userID)
		} else {
			var creatorID int
			db.QueryRow(`SELECT creator_id FROM groups_ WHERE id = ?`, req.GroupID).Scan(&creatorID)
			if creatorID != userID {
				http.Error(w, "Only the group creator can decline requests", 403)
				return
			}
			db.Exec(`DELETE FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'pending'`, req.GroupID, req.TargetID)
		}
		json.NewEncoder(w).Encode(map[string]string{"message": "Declined"})
	}
}

func leaveGroup(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	var req struct {
		GroupID int `json:"groupId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", 400)
		return
	}

	// Creator cannot leave
	var creatorID int
	db.QueryRow(`SELECT creator_id FROM groups_ WHERE id = ?`, req.GroupID).Scan(&creatorID)
	if creatorID == userID {
		http.Error(w, "Creator cannot leave the group", 400)
		return
	}

	db.Exec(`DELETE FROM group_members WHERE group_id = ? AND user_id = ?`, req.GroupID, userID)
	json.NewEncoder(w).Encode(map[string]string{"message": "Left group"})
}

func removeGroupMember(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	var req struct {
		GroupID  int `json:"groupId"`
		TargetID int `json:"targetId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", 400)
		return
	}
	if req.GroupID == 0 || req.TargetID == 0 {
		http.Error(w, "Invalid input", 400)
		return
	}

	var creatorID int
	db.QueryRow(`SELECT creator_id FROM groups_ WHERE id = ?`, req.GroupID).Scan(&creatorID)
	if creatorID != userID {
		http.Error(w, "Only the group creator can remove members", 403)
		return
	}
	if req.TargetID == creatorID {
		http.Error(w, "Cannot remove the group creator", 400)
		return
	}

	_, err := db.Exec(`DELETE FROM group_members WHERE group_id = ? AND user_id = ?`, req.GroupID, req.TargetID)
	if err != nil {
		http.Error(w, "Failed to remove member", 500)
		return
	}

	// Notify the removed user to refresh group list.
	importJSON, _ := json.Marshal(map[string]interface{}{
		"type":    "group_membership_update",
		"groupId": req.GroupID,
	})
	hub.sendToUser(req.TargetID, importJSON)

	json.NewEncoder(w).Encode(map[string]string{"message": "Removed"})
}

// ==================== Group Events ====================

func createGroupEvent(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	var req struct {
		GroupID     int    `json:"groupId"`
		Title       string `json:"title"`
		Description string `json:"description"`
		EventTime   string `json:"eventTime"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", 400)
		return
	}
	if req.Title == "" || req.EventTime == "" {
		http.Error(w, "Title and event time are required", 400)
		return
	}

	eventTime, parseErr := parseGroupEventTime(req.EventTime)
	if parseErr != nil {
		http.Error(w, "Invalid event time", 400)
		return
	}
	if !eventTime.After(time.Now()) {
		http.Error(w, "Event time must be in the future", 400)
		return
	}

	// Must be accepted member
	var status string
	err := db.QueryRow(`SELECT status FROM group_members WHERE group_id = ? AND user_id = ?`, req.GroupID, userID).Scan(&status)
	if err != nil || status != "accepted" {
		http.Error(w, "Not a member of this group", 403)
		return
	}

	result, err := db.Exec(`INSERT INTO group_events(group_id, creator_id, title, description, event_time) VALUES(?, ?, ?, ?, ?)`,
		req.GroupID, userID, req.Title, req.Description, req.EventTime)
	if err != nil {
		http.Error(w, "Failed to create event", 500)
		return
	}
	eventID, _ := result.LastInsertId()

	// Notify all group members via WS (for live event refresh)
	wsNotif, _ := json.Marshal(map[string]interface{}{
		"type":    "group_event",
		"groupId": req.GroupID,
	})
	hub.sendToGroup(req.GroupID, wsNotif, -1)

	// Persist notification for each member (except creator)
	var groupTitle3, creatorName string
	db.QueryRow(`SELECT title FROM groups_ WHERE id = ?`, req.GroupID).Scan(&groupTitle3)
	db.QueryRow(`SELECT COALESCE(NULLIF(nickname,''), firstName || ' ' || lastName) FROM users WHERE id = ?`, userID).Scan(&creatorName)
	memberRows, _ := db.Query(`SELECT user_id FROM group_members WHERE group_id = ? AND status = 'accepted' AND user_id != ?`, req.GroupID, userID)
	if memberRows != nil {
		defer memberRows.Close()
		for memberRows.Next() {
			var mid int
			memberRows.Scan(&mid)
			createNotif(mid, userID, "group_event", "New event in "+groupTitle3+": "+req.Title, int(eventID))
		}
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"message": "Event created", "eventId": eventID})
}

func parseGroupEventTime(raw string) (time.Time, error) {
	layouts := []string{
		"2006-01-02T15:04",
		"2006-01-02T15:04:05",
		time.RFC3339,
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid event time format")
}

func getGroupEvents(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	groupIDStr := r.URL.Query().Get("groupId")
	if groupIDStr == "" {
		http.Error(w, "groupId required", 400)
		return
	}
	groupID, _ := strconv.Atoi(groupIDStr)

	// Must be accepted member
	var status string
	err := db.QueryRow(`SELECT status FROM group_members WHERE group_id = ? AND user_id = ?`, groupID, userID).Scan(&status)
	if err != nil || status != "accepted" {
		http.Error(w, "Not a member of this group", 403)
		return
	}

	rows, err := db.Query(`
		SELECT e.id, e.title, e.description, e.event_time, e.created_at,
		       u.firstName, u.lastName, u.nickname,
		       (SELECT COUNT(*) FROM event_responses WHERE event_id = e.id AND response = 'going') as going_count,
		       (SELECT COUNT(*) FROM event_responses WHERE event_id = e.id AND response = 'not_going') as not_going_count,
		       COALESCE((SELECT response FROM event_responses WHERE event_id = e.id AND user_id = ?), '') as my_response
		FROM group_events e
		JOIN users u ON e.creator_id = u.id
		WHERE e.group_id = ?
		ORDER BY e.event_time ASC
	`, userID, groupID)
	if err != nil {
		http.Error(w, "Failed to fetch events", 500)
		return
	}
	defer rows.Close()

	type Event struct {
		ID            int    `json:"id"`
		Title         string `json:"title"`
		Description   string `json:"description"`
		EventTime     string `json:"eventTime"`
		CreatedAt     string `json:"createdAt"`
		CreatorName   string `json:"creatorName"`
		GoingCount    int    `json:"goingCount"`
		NotGoingCount int    `json:"notGoingCount"`
		MyResponse    string `json:"myResponse"`
	}

	var events []Event
	for rows.Next() {
		var e Event
		var firstName, lastName, nickname string
		rows.Scan(&e.ID, &e.Title, &e.Description, &e.EventTime, &e.CreatedAt,
			&firstName, &lastName, &nickname,
			&e.GoingCount, &e.NotGoingCount, &e.MyResponse)
		if nickname != "" {
			e.CreatorName = nickname
		} else {
			e.CreatorName = firstName + " " + lastName
		}
		events = append(events, e)
	}
	if events == nil {
		events = []Event{}
	}
	json.NewEncoder(w).Encode(events)
}

func respondGroupEvent(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	var req struct {
		EventID  int    `json:"eventId"`
		Response string `json:"response"` // "going" or "not_going"
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", 400)
		return
	}
	if req.Response != "going" && req.Response != "not_going" {
		http.Error(w, "Response must be 'going' or 'not_going'", 400)
		return
	}

	// Must be member of the group this event belongs to
	var groupID int
	err := db.QueryRow(`SELECT group_id FROM group_events WHERE id = ?`, req.EventID).Scan(&groupID)
	if err != nil {
		http.Error(w, "Event not found", 404)
		return
	}
	var status string
	err = db.QueryRow(`SELECT status FROM group_members WHERE group_id = ? AND user_id = ?`, groupID, userID).Scan(&status)
	if err != nil || status != "accepted" {
		http.Error(w, "Not a member of this group", 403)
		return
	}

	_, err = db.Exec(`INSERT INTO event_responses(event_id, user_id, response) VALUES(?, ?, ?)
		ON CONFLICT(event_id, user_id) DO UPDATE SET response = excluded.response`,
		req.EventID, userID, req.Response)
	if err != nil {
		http.Error(w, "Failed to save response", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Response saved"})
}

// ==================== Group Chat Messages (REST fallback) ====================

func getGroupMessages(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}

	groupIDStr := r.URL.Query().Get("groupId")
	if groupIDStr == "" {
		http.Error(w, "groupId required", 400)
		return
	}
	groupID, _ := strconv.Atoi(groupIDStr)

	// Must be accepted member
	var status string
	err := db.QueryRow(`SELECT status FROM group_members WHERE group_id = ? AND user_id = ?`, groupID, userID).Scan(&status)
	if err != nil || status != "accepted" {
		http.Error(w, "Not a member of this group", 403)
		return
	}

	rows, err := db.Query(`
		SELECT gm.id, gm.content, gm.created_at, u.id, u.firstName, u.lastName, u.username, u.avatar
		FROM group_messages gm
		JOIN users u ON gm.user_id = u.id
		WHERE gm.group_id = ?
		ORDER BY gm.created_at ASC
	`, groupID)
	if err != nil {
		http.Error(w, "Failed to fetch messages", 500)
		return
	}
	defer rows.Close()

	type Message struct {
		ID        int    `json:"id"`
		Content   string `json:"content"`
		CreatedAt string `json:"createdAt"`
		UserID    int    `json:"userId"`
		UserName  string `json:"userName"`
		Avatar    string `json:"avatar"`
	}

	var messages []Message
	for rows.Next() {
		var m Message
		var firstName, lastName, username string
		rows.Scan(&m.ID, &m.Content, &m.CreatedAt, &m.UserID, &firstName, &lastName, &username, &m.Avatar)
		if username != "" {
			m.UserName = username
		} else {
			m.UserName = firstName + " " + lastName
		}
		messages = append(messages, m)
	}
	if messages == nil {
		messages = []Message{}
	}
	json.NewEncoder(w).Encode(messages)
}
