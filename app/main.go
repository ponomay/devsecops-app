package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"
)

var version = "dev"

func routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "DevSecOps Application\n")
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "healthy\n")
	})

	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ready\n")
	})

	mux.HandleFunc("GET /version", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, version+"\n")
	})
	mux.HandleFunc("GET /info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		info := map[string]string{
			"application": "devsecops-app",
			"version":     version,
		}

		if err := json.NewEncoder(w).Encode(info); err != nil {
			log.Printf("Failed to encode application info: %v", err)
		}
	})
	return mux
}

func main() {
	server := &http.Server{
		Addr:              ":8080",
		Handler:           routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}

	log.Println("Starting HTTP server on port 8080")
	log.Fatal(server.ListenAndServe())
}
