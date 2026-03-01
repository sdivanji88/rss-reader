/*
Package handler maps HTTP routes to store and service operations.

Each handler method is thin: parse request → call store/service → write JSON.
Business logic lives in the store or dedicated service packages, not here.
*/
package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"rss-reader/backend/internal/ai"
	"rss-reader/backend/internal/rss"
	"rss-reader/backend/internal/store"
)

// Handler holds dependencies injected at startup.
type Handler struct {
	store    *store.Store
	aiClient *ai.Client
}

func New(s *store.Store, aiClient *ai.Client) *Handler {
	return &Handler{store: s, aiClient: aiClient}
}

// RegisterRoutes wires all API endpoints onto the given Chi router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/api", func(r chi.Router) {
		// Feeds
		r.Get("/feeds", h.listFeeds)
		r.Post("/feeds", h.createFeed)
		r.Get("/feeds/{id}", h.getFeed)
		r.Put("/feeds/{id}", h.updateFeed)
		r.Delete("/feeds/{id}", h.deleteFeed)
		r.Get("/feeds/{id}/articles", h.listArticles)
		r.Post("/feeds/{id}/refresh", h.refreshFeed)
		r.Get("/feeds/tree", h.feedTree)

		// Folders
		r.Get("/folders", h.listFolders)
		r.Post("/folders", h.createFolder)
		r.Delete("/folders/{id}", h.deleteFolder)

		// Sources (convenience endpoints for adding specific source types)
		r.Post("/sources/website", h.addWebsite)
		r.Post("/sources/reddit", h.addReddit)
		r.Post("/sources/google-news", h.addGoogleNews)
		r.Post("/sources/opml", h.addOPML)

		// My Feed (recent articles from subscribed feeds)
		r.Get("/my-feed", h.myFeed)

		// AI Feed
		r.Post("/ai-feed", h.createAIFeed)
		r.Get("/ai-feeds", h.listAIFeeds)

		// Search
		r.Get("/search", h.search)

		// Read Later
		r.Get("/read-later", h.listReadLater)
		r.Post("/read-later", h.addReadLater)
		r.Delete("/read-later/{articleId}", h.removeReadLater)

		// Recently Read
		r.Get("/recently-read", h.listRecentlyRead)
		r.Post("/recently-read", h.recordRead)

		// Favorites
		r.Get("/favorites", h.listFavorites)
		r.Post("/favorites", h.addFavorite)
		r.Delete("/favorites/{entityType}/{entityId}", h.removeFavorite)
	})
}

// --- Feeds ---

func (h *Handler) listFeeds(w http.ResponseWriter, r *http.Request) {
	feeds, err := h.store.ListFeeds(defaultUserID())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, feeds)
}

func (h *Handler) createFeed(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL        string `json:"url"`
		Title      string `json:"title"`
		SourceType string `json:"source_type"`
		FolderID   *int64 `json:"folder_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.URL == "" {
		writeError(w, http.StatusBadRequest, "url is required")
		return
	}
	if req.SourceType == "" {
		req.SourceType = "website"
	}

	// Auto-detect title if not provided
	if req.Title == "" {
		if title, err := rss.FetchFeedTitle(req.URL); err == nil && title != "" {
			req.Title = title
		} else {
			req.Title = req.URL
		}
	}

	feed := &store.Feed{
		URL:        req.URL,
		Title:      req.Title,
		SourceType: req.SourceType,
		FolderID:   req.FolderID,
		UserID:     defaultUserID(),
	}
	if err := h.store.CreateFeed(feed); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Fetch articles in background
	go h.fetchAndStoreArticles(feed.ID, feed.URL)

	writeJSON(w, http.StatusCreated, feed)
}

func (h *Handler) getFeed(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid feed id")
		return
	}
	feed, err := h.store.GetFeed(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if feed == nil {
		writeError(w, http.StatusNotFound, "feed not found")
		return
	}
	writeJSON(w, http.StatusOK, feed)
}

func (h *Handler) updateFeed(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid feed id")
		return
	}
	var req struct {
		URL        string `json:"url"`
		Title      string `json:"title"`
		SourceType string `json:"source_type"`
		FolderID   *int64 `json:"folder_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	feed := &store.Feed{
		ID:         id,
		URL:        req.URL,
		Title:      req.Title,
		SourceType: req.SourceType,
		FolderID:   req.FolderID,
	}
	if err := h.store.UpdateFeed(feed); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, feed)
}

func (h *Handler) deleteFeed(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid feed id")
		return
	}
	if err := h.store.DeleteFeed(id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listArticles(w http.ResponseWriter, r *http.Request) {
	feedID, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid feed id")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	articles, err := h.store.ListArticles(feedID, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, articles)
}

func (h *Handler) refreshFeed(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid feed id")
		return
	}
	feed, err := h.store.GetFeed(id)
	if err != nil || feed == nil {
		writeError(w, http.StatusNotFound, "feed not found")
		return
	}
	count := h.fetchAndStoreArticles(feed.ID, feed.URL)
	writeJSON(w, http.StatusOK, map[string]int{"new_articles": count})
}

func (h *Handler) feedTree(w http.ResponseWriter, r *http.Request) {
	tree, err := h.store.BuildFeedTree(defaultUserID())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

// --- Folders ---

func (h *Handler) listFolders(w http.ResponseWriter, r *http.Request) {
	folders, err := h.store.ListFolders(defaultUserID())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, folders)
}

func (h *Handler) createFolder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		ParentID *int64 `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	folder := &store.Folder{
		Name:     req.Name,
		ParentID: req.ParentID,
		UserID:   defaultUserID(),
	}
	if err := h.store.CreateFolder(folder); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, folder)
}

func (h *Handler) deleteFolder(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid folder id")
		return
	}
	if err := h.store.DeleteFolder(id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Source Addition (convenience endpoints) ---

func (h *Handler) addWebsite(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL      string `json:"url"`
		FolderID *int64 `json:"folder_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.URL == "" {
		writeError(w, http.StatusBadRequest, "url is required")
		return
	}

	// Try to discover RSS feeds from the URL
	feedURLs, err := rss.DiscoverFeeds(req.URL)
	if err != nil || len(feedURLs) == 0 {
		// Fall back: treat the URL itself as an RSS feed
		feedURLs = []string{req.URL}
	}

	var feeds []store.Feed
	for _, feedURL := range feedURLs {
		title, _ := rss.FetchFeedTitle(feedURL)
		if title == "" {
			title = feedURL
		}
		feed := &store.Feed{
			URL:        feedURL,
			Title:      title,
			SourceType: "website",
			FolderID:   req.FolderID,
			UserID:     defaultUserID(),
		}
		if err := h.store.CreateFeed(feed); err != nil {
			continue
		}
		go h.fetchAndStoreArticles(feed.ID, feed.URL)
		feeds = append(feeds, *feed)
	}

	writeJSON(w, http.StatusCreated, feeds)
}

func (h *Handler) addReddit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Subreddit string `json:"subreddit"`
		FolderID  *int64 `json:"folder_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Subreddit == "" {
		writeError(w, http.StatusBadRequest, "subreddit is required")
		return
	}

	feedURL := store.BuildRedditRSS(req.Subreddit)
	feed := &store.Feed{
		URL:        feedURL,
		Title:      "r/" + req.Subreddit,
		SourceType: "reddit",
		FolderID:   req.FolderID,
		UserID:     defaultUserID(),
	}
	if err := h.store.CreateFeed(feed); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	go h.fetchAndStoreArticles(feed.ID, feed.URL)
	writeJSON(w, http.StatusCreated, feed)
}

func (h *Handler) addGoogleNews(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Topic    string `json:"topic"`
		FolderID *int64 `json:"folder_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Topic == "" {
		writeError(w, http.StatusBadRequest, "topic is required")
		return
	}

	feedURL := store.BuildGoogleNewsRSS(req.Topic)
	feed := &store.Feed{
		URL:        feedURL,
		Title:      "Google News: " + req.Topic,
		SourceType: "google_news",
		FolderID:   req.FolderID,
		UserID:     defaultUserID(),
	}
	if err := h.store.CreateFeed(feed); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	go h.fetchAndStoreArticles(feed.ID, feed.URL)
	writeJSON(w, http.StatusCreated, feed)
}

// --- My Feed ---

func (h *Handler) myFeed(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	articles, err := h.store.RecentArticles(defaultUserID(), limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, articles)
}

// --- AI Feed ---

func (h *Handler) createAIFeed(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Query string `json:"query"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Query == "" {
		writeError(w, http.StatusBadRequest, "query is required")
		return
	}

	if h.aiClient == nil {
		writeError(w, http.StatusServiceUnavailable, "AI service not configured")
		return
	}

	result, err := h.aiClient.GenerateAIFeed(req.Query)
	if err != nil {
		writeError(w, http.StatusBadGateway, "AI service error: "+err.Error())
		return
	}

	resultJSON, _ := json.Marshal(result)
	af := &store.AIFeed{
		UserID: defaultUserID(),
		Query:  req.Query,
		Result: string(resultJSON),
	}
	if err := h.store.CreateAIFeed(af); err != nil {
		log.Printf("failed to save AI feed result: %v", err)
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) listAIFeeds(w http.ResponseWriter, r *http.Request) {
	feeds, err := h.store.ListAIFeeds(defaultUserID())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, feeds)
}

// --- Search ---

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		writeError(w, http.StatusBadRequest, "q parameter is required")
		return
	}
	maxResults := 10
	if n, err := strconv.Atoi(r.URL.Query().Get("max_results")); err == nil && n > 0 {
		maxResults = n
	}

	if h.aiClient == nil {
		writeError(w, http.StatusServiceUnavailable, "search service not configured")
		return
	}

	results, err := h.aiClient.Search(query, maxResults)
	if err != nil {
		writeError(w, http.StatusBadGateway, "search error: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, results)
}

// --- Read Later ---

func (h *Handler) listReadLater(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListReadLater(defaultUserID())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) addReadLater(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ArticleID int64 `json:"article_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.store.AddReadLater(defaultUserID(), req.ArticleID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) removeReadLater(w http.ResponseWriter, r *http.Request) {
	articleID, err := parseID(chi.URLParam(r, "articleId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid article id")
		return
	}
	if err := h.store.RemoveReadLater(defaultUserID(), articleID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Recently Read ---

func (h *Handler) listRecentlyRead(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListRecentlyRead(defaultUserID())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) recordRead(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ArticleID int64 `json:"article_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.store.RecordRead(defaultUserID(), req.ArticleID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// --- Favorites ---

func (h *Handler) listFavorites(w http.ResponseWriter, r *http.Request) {
	favs, err := h.store.ListFavorites(defaultUserID())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, favs)
}

func (h *Handler) addFavorite(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EntityType string `json:"entity_type"`
		EntityID   int64  `json:"entity_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.EntityType == "" || req.EntityID == 0 {
		writeError(w, http.StatusBadRequest, "entity_type and entity_id are required")
		return
	}
	if err := h.store.AddFavorite(defaultUserID(), req.EntityType, req.EntityID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) removeFavorite(w http.ResponseWriter, r *http.Request) {
	entityType := chi.URLParam(r, "entityType")
	entityID, err := parseID(chi.URLParam(r, "entityId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid entity id")
		return
	}
	if err := h.store.RemoveFavorite(defaultUserID(), entityType, entityID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Feed refresh ---

func (h *Handler) fetchAndStoreArticles(feedID int64, feedURL string) int {
	items, err := rss.FetchArticles(feedURL)
	if err != nil {
		log.Printf("failed to fetch articles from %s: %v", feedURL, err)
		return 0
	}
	count := 0
	for _, item := range items {
		var imgURL *string
		if item.ImageURL != "" {
			imgURL = &item.ImageURL
		}
		a := &store.Article{
			FeedID:      feedID,
			URL:         item.URL,
			Title:       item.Title,
			Content:     item.Content,
			Author:      item.Author,
			ImageURL:    imgURL,
			PublishedAt: item.PublishedAt.Format(time.RFC3339),
		}
		if err := h.store.UpsertArticle(a); err != nil {
			log.Printf("failed to upsert article %s: %v", item.URL, err)
			continue
		}
		count++
	}
	return count
}

// --- Helpers ---

func defaultUserID() int64 { return 1 }

func parseID(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v == nil {
		v = []struct{}{}
	}
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
