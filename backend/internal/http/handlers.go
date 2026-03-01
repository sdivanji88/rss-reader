package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"rss-reader/backend/internal/store"
)

type Handler struct {
	store          *store.Store
	aiServiceURL   string
	searchProxyURL string
}

func NewHandler(s *store.Store, aiServiceURL string) *Handler {
	return &Handler{
		store:          s,
		aiServiceURL:   strings.TrimRight(aiServiceURL, "/"),
		searchProxyURL: strings.TrimRight(aiServiceURL, "/"),
	}
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) listFeeds(w http.ResponseWriter, r *http.Request) {
	feeds, err := h.store.ListFeeds(extractUserID(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, feeds)
}

func (h *Handler) createFeed(w http.ResponseWriter, r *http.Request) {
	var in store.Feed
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode feed payload: %w", err))
		return
	}
	in.UserID = extractUserID(r)
	if err := h.store.CreateFeed(&in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, in)
}

func (h *Handler) getFeed(w http.ResponseWriter, r *http.Request) {
	feedID, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	feed, err := h.store.GetFeed(feedID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, feed)
}

func (h *Handler) updateFeed(w http.ResponseWriter, r *http.Request) {
	feedID, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	var in store.Feed
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode feed payload: %w", err))
		return
	}
	in.ID = feedID
	if err := h.store.UpdateFeed(&in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, in)
}

func (h *Handler) deleteFeed(w http.ResponseWriter, r *http.Request) {
	feedID, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	if err := h.store.DeleteFeed(feedID); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listFeedArticles(w http.ResponseWriter, r *http.Request) {
	feedID, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	limit := parseIntDefault(r.URL.Query().Get("limit"), 20)
	offset := parseIntDefault(r.URL.Query().Get("offset"), 0)
	articles, err := h.store.ListArticles(feedID, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, articles)
}

func (h *Handler) addSourceWebsite(w http.ResponseWriter, r *http.Request) {
	type request struct {
		URL   string `json:"url"`
		Title string `json:"title"`
	}
	var in request
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode website source payload: %w", err))
		return
	}
	feed := &store.Feed{
		URL:        in.URL,
		Title:      in.Title,
		SourceType: "website",
		UserID:     extractUserID(r),
	}
	if err := h.store.CreateFeed(feed); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, feed)
}

func (h *Handler) addSourceReddit(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Subreddit string `json:"subreddit"`
	}
	var in request
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode subreddit payload: %w", err))
		return
	}
	subreddit := strings.TrimPrefix(strings.TrimSpace(in.Subreddit), "r/")
	feedURL := fmt.Sprintf("https://www.reddit.com/r/%s/.rss", url.PathEscape(subreddit))
	feed := &store.Feed{
		URL:        feedURL,
		Title:      "r/" + subreddit,
		SourceType: "reddit",
		UserID:     extractUserID(r),
	}
	if err := h.store.CreateFeed(feed); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, feed)
}

func (h *Handler) addSourceGoogleNews(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Topic string `json:"topic"`
	}
	var in request
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode google news payload: %w", err))
		return
	}
	topic := strings.TrimSpace(in.Topic)
	q := url.QueryEscape(topic)
	feedURL := fmt.Sprintf("https://news.google.com/rss/search?q=%s&hl=en-US&gl=US&ceid=US:en", q)
	feed := &store.Feed{
		URL:        feedURL,
		Title:      topic,
		SourceType: "google_news",
		UserID:     extractUserID(r),
	}
	if err := h.store.CreateFeed(feed); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, feed)
}

func (h *Handler) aiFeed(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	resp, err := http.Post(h.aiServiceURL+"/ai-feed", "application/json", bytes.NewReader(payload))
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Errorf("call ai service: %w", err))
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(body)
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	searchURL := h.searchProxyURL + "/search?q=" + url.QueryEscape(q)
	resp, err := http.Get(searchURL)
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Errorf("proxy search: %w", err))
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(body)
}

func (h *Handler) listReadLater(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListReadLater(extractUserID(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) addReadLater(w http.ResponseWriter, r *http.Request) {
	type request struct {
		ArticleID int64 `json:"article_id"`
	}
	var in request
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode read-later payload: %w", err))
		return
	}
	if err := h.store.AddReadLater(extractUserID(r), in.ArticleID); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) deleteReadLater(w http.ResponseWriter, r *http.Request) {
	articleID := parseInt64Default(r.URL.Query().Get("article_id"), 0)
	if articleID == 0 {
		writeError(w, http.StatusBadRequest, errorsf("article_id query parameter is required"))
		return
	}
	if err := h.store.RemoveReadLater(extractUserID(r), articleID); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listRecentlyRead(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListRecentlyRead(extractUserID(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) addRecentlyRead(w http.ResponseWriter, r *http.Request) {
	type request struct {
		ArticleID int64 `json:"article_id"`
	}
	var in request
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode recently-read payload: %w", err))
		return
	}
	if err := h.store.RecordRead(extractUserID(r), in.ArticleID); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) listFavorites(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListFavorites(extractUserID(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) addFavorite(w http.ResponseWriter, r *http.Request) {
	var in store.Favorite
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode favorite payload: %w", err))
		return
	}
	in.UserID = extractUserID(r)
	if err := h.store.AddFavorite(in.UserID, in.EntityType, in.EntityID); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) deleteFavorite(w http.ResponseWriter, r *http.Request) {
	entityType := r.URL.Query().Get("entity_type")
	entityID := parseInt64Default(r.URL.Query().Get("entity_id"), 0)
	if entityType == "" || entityID == 0 {
		writeError(w, http.StatusBadRequest, errorsf("entity_type and entity_id query parameters are required"))
		return
	}
	if err := h.store.RemoveFavorite(extractUserID(r), entityType, entityID); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) feedTree(w http.ResponseWriter, r *http.Request) {
	tree, err := h.store.BuildFeedTree(extractUserID(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

func extractUserID(r *http.Request) int64 {
	id := parseInt64Default(r.Header.Get("X-User-ID"), 1)
	if id <= 0 {
		return 1
	}
	return id
}

func readPathID(w http.ResponseWriter, r *http.Request, key string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, key), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, errorsf("invalid path id"))
		return 0, false
	}
	return id, true
}

func parseIntDefault(v string, fallback int) int {
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

func parseInt64Default(v string, fallback int64) int64 {
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return fallback
	}
	return n
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func errorsf(msg string) error {
	return fmt.Errorf(msg)
}
