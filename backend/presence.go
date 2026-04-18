package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func presenceHandler(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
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

	online := hub.isOnline(userID)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"online": online,
	})
}
