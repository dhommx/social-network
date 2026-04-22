package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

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

	var actorName string
	db.QueryRow(`SELECT COALESCE(NULLIF(nickname,''), firstName || ' ' || lastName) FROM users WHERE id = ?`, userID).Scan(&actorName)
	createNotif(targetID, userID, "follow_request", actorName+" sent you a follow request", userID)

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
	if _, ok := requireUser(w, r); !ok {
		return
	}

	id := r.URL.Query().Get("id")

	var followers int
	var following int

	db.QueryRow(`SELECT COUNT(*) FROM followers WHERE following_id=?`, id).Scan(&followers)
	db.QueryRow(`SELECT COUNT(*) FROM followers WHERE follower_id=?`, id).Scan(&following)

	json.NewEncoder(w).Encode(map[string]int{"followers": followers, "following": following})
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

	json.NewEncoder(w).Encode(map[string]bool{"isFollowing": isFollowingUser, "isRequested": requestCount > 0})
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
		Username  string `json:"username"`
		Nickname  string `json:"nickname"`
		Avatar    string `json:"avatar"`
	}

	rows, err := db.Query(`SELECT u.id, u.firstName, u.lastName, u.username, u.nickname, u.avatar FROM follow_requests fr JOIN users u ON fr.follower_id = u.id WHERE fr.following_id = ?`, userID)
	if err != nil {
		http.Error(w, "Failed to fetch follow requests", 500)
		return
	}
	defer rows.Close()

	var requests []Request
	for rows.Next() {
		var req Request
		rows.Scan(&req.ID, &req.FirstName, &req.LastName, &req.Username, &req.Nickname, &req.Avatar)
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
		// Notify the requester in real-time so their Follow button updates
		if notif, err2 := json.Marshal(map[string]interface{}{
			"type":     "follow_accepted",
			"byUserId": userID,
		}); err2 == nil {
			hub.sendToUser(req.FollowerID, notif)
		}
	}

	_, err = db.Exec(`DELETE FROM follow_requests WHERE follower_id = ? AND following_id = ?`, req.FollowerID, userID)
	if err != nil {
		http.Error(w, "Failed to remove follow request", 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Request processed"})
}

func getFollowersList(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := requireUser(w, r)
	if !ok {
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id required", 400)
		return
	}
	targetID, err := strconv.Atoi(id)
	if err != nil || targetID <= 0 {
		http.Error(w, "Invalid id", 400)
		return
	}

	if targetID != viewerID {
		var isPrivate bool
		err = db.QueryRow("SELECT is_private FROM users WHERE id = ?", targetID).Scan(&isPrivate)
		if err != nil {
			http.Error(w, "User not found", 404)
			return
		}
		if isPrivate && !isFollowing(viewerID, targetID) {
			http.Error(w, "This profile is private", http.StatusForbidden)
			return
		}
	}

	rows, err := db.Query(`SELECT u.id, u.firstName, u.lastName, u.username, u.nickname, u.avatar FROM followers f JOIN users u ON f.follower_id = u.id WHERE f.following_id = ?`, targetID)
	if err != nil {
		http.Error(w, "Failed to fetch followers", 500)
		return
	}
	defer rows.Close()

	type User struct {
		ID        int    `json:"id"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		Username  string `json:"username"`
		Nickname  string `json:"nickname"`
		Avatar    string `json:"avatar"`
	}
	var list []User
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Username, &u.Nickname, &u.Avatar)
		list = append(list, u)
	}
	if list == nil {
		list = []User{}
	}
	json.NewEncoder(w).Encode(list)
}

func getFollowingList(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := requireUser(w, r)
	if !ok {
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id required", 400)
		return
	}
	targetID, err := strconv.Atoi(id)
	if err != nil || targetID <= 0 {
		http.Error(w, "Invalid id", 400)
		return
	}

	if targetID != viewerID {
		var isPrivate bool
		err = db.QueryRow("SELECT is_private FROM users WHERE id = ?", targetID).Scan(&isPrivate)
		if err != nil {
			http.Error(w, "User not found", 404)
			return
		}
		if isPrivate && !isFollowing(viewerID, targetID) {
			http.Error(w, "This profile is private", http.StatusForbidden)
			return
		}
	}

	rows, err := db.Query(`SELECT u.id, u.firstName, u.lastName, u.username, u.nickname, u.avatar FROM followers f JOIN users u ON f.following_id = u.id WHERE f.follower_id = ?`, targetID)
	if err != nil {
		http.Error(w, "Failed to fetch following", 500)
		return
	}
	defer rows.Close()

	type User struct {
		ID        int    `json:"id"`
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
		Username  string `json:"username"`
		Nickname  string `json:"nickname"`
		Avatar    string `json:"avatar"`
	}
	var list []User
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Username, &u.Nickname, &u.Avatar)
		list = append(list, u)
	}
	if list == nil {
		list = []User{}
	}
	json.NewEncoder(w).Encode(list)
}
