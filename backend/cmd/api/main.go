package main

import (
	"log"
	"net/http"
	"os"

	httpapi "rss-reader/backend/internal/http"
	"rss-reader/backend/internal/store"
)

func main() {
	dbPath := envOrDefault("SQLITE_PATH", "./rss_reader.db")
	aiServiceURL := envOrDefault("AI_SERVICE_URL", "http://localhost:2024")
	port := envOrDefault("PORT", "8080")

	s, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer s.Close()

	if err := s.Migrate(); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	handler := httpapi.NewHandler(s, aiServiceURL)
	router := httpapi.NewRouter(handler)

	log.Printf("backend API listening on :%s", port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("serve http: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}
