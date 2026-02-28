package httpapi

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(handler *Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/health", handler.health)

	r.Route("/feeds", func(r chi.Router) {
		r.Get("/", handler.listFeeds)
		r.Post("/", handler.createFeed)
		r.Get("/tree", handler.feedTree)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", handler.getFeed)
			r.Put("/", handler.updateFeed)
			r.Delete("/", handler.deleteFeed)
			r.Get("/articles", handler.listFeedArticles)
		})
	})

	r.Route("/sources", func(r chi.Router) {
		r.Post("/website", handler.addSourceWebsite)
		r.Post("/reddit", handler.addSourceReddit)
		r.Post("/google-news", handler.addSourceGoogleNews)
	})

	r.Post("/ai-feed", handler.aiFeed)
	r.Get("/search", handler.search)

	r.Route("/read-later", func(r chi.Router) {
		r.Get("/", handler.listReadLater)
		r.Post("/", handler.addReadLater)
		r.Delete("/", handler.deleteReadLater)
	})

	r.Route("/recently-read", func(r chi.Router) {
		r.Get("/", handler.listRecentlyRead)
		r.Post("/", handler.addRecentlyRead)
	})

	r.Route("/favorites", func(r chi.Router) {
		r.Get("/", handler.listFavorites)
		r.Post("/", handler.addFavorite)
		r.Delete("/", handler.deleteFavorite)
	})

	return r
}
