package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// Mypost returns posts for a given user profile, respecting privacy.
// If no id query param is provided, it returns posts for the logged-in user.
func Mypost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	viewerID, ok := requireUser(w, r)
	if !ok {
		return
	}

	targetIDStr := r.URL.Query().Get("id")
	if targetIDStr == "" {
		targetIDStr = strconv.Itoa(viewerID)
	}

	targetID, err := strconv.Atoi(targetIDStr)
	if err != nil {
		http.Error(w, "Invalid user id", http.StatusBadRequest)
		return
	}

	// Privacy check: if viewing someone else's profile, enforce their privacy setting.
	if targetID != viewerID {
		var isPrivate bool
		row := db.QueryRow("SELECT is_private FROM users WHERE id = ?", targetID)
		if err := row.Scan(&isPrivate); err != nil {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		if isPrivate && !isFollowing(viewerID, targetID) {
			http.Error(w, "This profile is private", http.StatusForbidden)
			return
		}
	}

	rows, err := db.Query(`
		SELECT p.id, p.content, p.image, p.created_at, COALESCE(p.privacy, 'public'),
		       u.id, u.firstName, u.lastName, u.username, u.avatar
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.user_id = ?
		ORDER BY p.created_at DESC
	`, targetID)
	if err != nil {
		http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []map[string]interface{}
	for rows.Next() {
		var p struct {
			ID        int
			Content   string
			Image     string
			CreatedAt string
			Privacy   string
			UserID    int
			FirstName string
			LastName  string
			Username  string
			Avatar    string
		}

		if err := rows.Scan(&p.ID, &p.Content, &p.Image, &p.CreatedAt, &p.Privacy, &p.UserID, &p.FirstName, &p.LastName, &p.Username, &p.Avatar); err != nil {
			continue
		}

		// If viewing someone else's posts, respect post-level privacy
		if targetID != viewerID {
			switch p.Privacy {
			case "public":
				// visible
			case "almost_private":
				if !isFollowing(viewerID, targetID) {
					continue
				}
			case "private":
				var count int
				db.QueryRow("SELECT COUNT(*) FROM post_viewers WHERE post_id = ? AND user_id = ?", p.ID, viewerID).Scan(&count)
				if count == 0 {
					continue
				}
			}
		}

		name := p.Username
		if name == "" {
			name = p.FirstName + " " + p.LastName
		}

		media, primaryImage := fetchPostMedia(p.ID, p.Image)

		// Get like stats
		var likes, dislikes int
		var userLikeType string
		db.QueryRow("SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND like_type = 'like'", p.ID).Scan(&likes)
		db.QueryRow("SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND like_type = 'dislike'", p.ID).Scan(&dislikes)
		likeErr := db.QueryRow("SELECT like_type FROM post_likes WHERE post_id = ? AND user_id = ?", p.ID, viewerID).Scan(&userLikeType)
		if likeErr != nil {
			userLikeType = ""
		}

		// Get comment count
		var commentCount int
		db.QueryRow("SELECT COUNT(*) FROM comments WHERE post_id = ?", p.ID).Scan(&commentCount)

		posts = append(posts, map[string]interface{}{
			"id":        p.ID,
			"content":   p.Content,
			"image":     primaryImage,
			"media":     media,
			"createdAt": p.CreatedAt,
			"privacy":   p.Privacy,
			"author": map[string]interface{}{
				"id":       p.UserID,
				"name":     name,
				"username": p.Username,
				"avatar":   p.Avatar,
			},
			"likes":        likes,
			"dislikes":     dislikes,
			"userLikeType": userLikeType,
			"commentCount": commentCount,
		})
	}

	if posts == nil {
		posts = []map[string]interface{}{}
	}
	json.NewEncoder(w).Encode(posts)
}
