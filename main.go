package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

func json200(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(v)
}

func main() {
	portStr := os.Getenv("API_PORT")
	if portStr == "" {
		portStr = "3000"
	}

	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 {
		port = 3000
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		json200(w, map[string]string{"message": "API is running"})
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		json200(w, map[string]string{"message": "healthy"})
	})

	mux.HandleFunc("GET /me", func(w http.ResponseWriter, r *http.Request) {
		json200(w, map[string]string{
			"name":   "Ace",
			"email":  "ashteni99@gmail.com",
			"github": "https://github.com/ace2489",
		})
	})

	log.Printf("Server starting on port %d\n", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), mux); err != nil {
		log.Fatalf("Server failed to start: %s", err)
	}
}
