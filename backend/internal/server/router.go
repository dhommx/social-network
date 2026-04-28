package server

import (
	"log"
	"net/http"
)

func Start() {
	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", CorsMiddleware(http.DefaultServeMux)))
}
