package main

import (
	"log"
	"net"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"rss-reader/backend/internal/ai"
	"rss-reader/backend/internal/handler"
	"rss-reader/backend/internal/store"
)

func serverAddress(port string) string {
	return net.JoinHostPort("127.0.0.1", port)
}

func main() {
	dbPath := envOr("DB_PATH", "rss-reader.db")
	port := envOr("PORT", "8080")
	aiServiceURL := envOr("AI_SERVICE_URL", "http://127.0.0.1:8000")

	s, err := store.New(dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer s.Close()

	aiClient := ai.NewClient(aiServiceURL)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://127.0.0.1:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	h := handler.New(s, aiClient)
	h.RegisterRoutes(r)

	addr := serverAddress(port)
	log.Printf("RSS Reader API listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
