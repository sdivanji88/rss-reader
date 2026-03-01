package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"rss-reader/backend/internal/store"
)

func TestNewHandlerTrimsServiceURL(t *testing.T) {
	h := NewHandler(nil, "http://localhost:8000/")
	if h.aiServiceURL != "http://localhost:8000" {
		t.Fatalf("expected trimmed aiServiceURL, got %q", h.aiServiceURL)
	}
	if h.searchProxyURL != "http://localhost:8000" {
		t.Fatalf("expected trimmed searchProxyURL, got %q", h.searchProxyURL)
	}
}

func TestHealthEndpointReturnsOK(t *testing.T) {
	h := NewHandler(nil, "http://localhost:8000")
	router := NewRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var body map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status=ok, got %#v", body)
	}
}

func TestSearchProxiesResponseAndEscapesQuery(t *testing.T) {
	searchServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			t.Fatalf("expected /search path, got %q", r.URL.Path)
		}
		if r.URL.Query().Get("q") != "go rss+testing" {
			t.Fatalf("unexpected query: %q", r.URL.Query().Get("q"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer searchServer.Close()

	h := &Handler{searchProxyURL: searchServer.URL}
	req := httptest.NewRequest(http.MethodGet, "/search?q=go+rss%2Btesting", nil)
	rr := httptest.NewRecorder()

	h.search(rr, req)

	if rr.Code != http.StatusAccepted {
		t.Fatalf("expected proxied status %d, got %d", http.StatusAccepted, rr.Code)
	}
	if rr.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected JSON content type, got %q", rr.Header().Get("Content-Type"))
	}
	if strings.TrimSpace(rr.Body.String()) != `{"ok":true}` {
		t.Fatalf("unexpected body: %q", rr.Body.String())
	}
}

func TestAddSourceRedditCreatesNormalizedFeed(t *testing.T) {
	s := setupTestStore(t)
	h := NewHandler(s, "http://localhost:8000")

	req := httptest.NewRequest(http.MethodPost, "/sources/reddit", strings.NewReader(`{"subreddit":"  r/golang  "}`))
	rr := httptest.NewRecorder()
	h.addSourceReddit(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rr.Code)
	}

	var feed store.Feed
	if err := json.Unmarshal(rr.Body.Bytes(), &feed); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if feed.URL != "https://www.reddit.com/r/golang/.rss" {
		t.Fatalf("unexpected feed URL: %q", feed.URL)
	}
	if feed.Title != "r/golang" {
		t.Fatalf("unexpected feed title: %q", feed.Title)
	}
	if feed.SourceType != "reddit" {
		t.Fatalf("unexpected source type: %q", feed.SourceType)
	}
}

func TestAddSourceGoogleNewsEscapesTopic(t *testing.T) {
	s := setupTestStore(t)
	h := NewHandler(s, "http://localhost:8000")

	topic := "ai safety & policy"
	reqBody := `{"topic":"` + topic + `"}`
	req := httptest.NewRequest(http.MethodPost, "/sources/google-news", strings.NewReader(reqBody))
	rr := httptest.NewRecorder()
	h.addSourceGoogleNews(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rr.Code)
	}

	var feed store.Feed
	if err := json.Unmarshal(rr.Body.Bytes(), &feed); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	expectedURL := "https://news.google.com/rss/search?q=" + url.QueryEscape(topic) + "&hl=en-US&gl=US&ceid=US:en"
	if feed.URL != expectedURL {
		t.Fatalf("unexpected feed URL: %q", feed.URL)
	}
	if feed.SourceType != "google_news" {
		t.Fatalf("unexpected source type: %q", feed.SourceType)
	}
}

func TestExtractUserIDDefaultsToOne(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if got := extractUserID(req); got != 1 {
		t.Fatalf("expected default user id 1, got %d", got)
	}

	req.Header.Set("X-User-ID", "0")
	if got := extractUserID(req); got != 1 {
		t.Fatalf("expected non-positive user id to fallback to 1, got %d", got)
	}

	req.Header.Set("X-User-ID", "abc")
	if got := extractUserID(req); got != 1 {
		t.Fatalf("expected invalid user id to fallback to 1, got %d", got)
	}
}

func TestReadPathIDRejectsInvalidIDs(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/feeds/abc", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "abc")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rr := httptest.NewRecorder()

	id, ok := readPathID(rr, req, "id")
	if ok {
		t.Fatalf("expected invalid id to fail, got id=%d", id)
	}
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestParseDefaultsHelpers(t *testing.T) {
	if got := parseIntDefault("3", 9); got != 3 {
		t.Fatalf("expected parsed int 3, got %d", got)
	}
	if got := parseIntDefault("-1", 9); got != 9 {
		t.Fatalf("expected fallback for negative int, got %d", got)
	}
	if got := parseIntDefault("bad", 9); got != 9 {
		t.Fatalf("expected fallback for invalid int, got %d", got)
	}

	if got := parseInt64Default("7", 11); got != 7 {
		t.Fatalf("expected parsed int64 7, got %d", got)
	}
	if got := parseInt64Default("bad", 11); got != 11 {
		t.Fatalf("expected fallback for invalid int64, got %d", got)
	}
}

func setupTestStore(t *testing.T) *store.Store {
	t.Helper()

	s, err := store.New(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() {
		_ = s.Close()
	})
	return s
}
