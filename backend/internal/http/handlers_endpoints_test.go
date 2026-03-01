package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"rss-reader/backend/internal/store"
)

func TestFeedCRUDHandlers(t *testing.T) {
	s := setupTestStore(t)
	h := NewHandler(s, "http://localhost:8000")

	createReq := httptest.NewRequest(http.MethodPost, "/feeds", strings.NewReader(`{"url":"https://example.com/rss.xml","title":"Example","source_type":"website"}`))
	createRR := httptest.NewRecorder()
	h.createFeed(createRR, createReq)
	if createRR.Code != http.StatusCreated {
		t.Fatalf("expected create status %d, got %d", http.StatusCreated, createRR.Code)
	}
	var created store.Feed
	if err := json.Unmarshal(createRR.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created feed: %v", err)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/feeds", nil)
	listRR := httptest.NewRecorder()
	h.listFeeds(listRR, listReq)
	if listRR.Code != http.StatusOK {
		t.Fatalf("expected list status %d, got %d", http.StatusOK, listRR.Code)
	}

	getReq := withURLParam(httptest.NewRequest(http.MethodGet, "/feeds/"+intToString(created.ID), nil), "id", intToString(created.ID))
	getRR := httptest.NewRecorder()
	h.getFeed(getRR, getReq)
	if getRR.Code != http.StatusOK {
		t.Fatalf("expected get status %d, got %d", http.StatusOK, getRR.Code)
	}

	updateReq := withURLParam(httptest.NewRequest(http.MethodPut, "/feeds/"+intToString(created.ID), strings.NewReader(`{"url":"https://example.com/new.xml","title":"Updated","source_type":"website"}`)), "id", intToString(created.ID))
	updateRR := httptest.NewRecorder()
	h.updateFeed(updateRR, updateReq)
	if updateRR.Code != http.StatusOK {
		t.Fatalf("expected update status %d, got %d", http.StatusOK, updateRR.Code)
	}

	deleteReq := withURLParam(httptest.NewRequest(http.MethodDelete, "/feeds/"+intToString(created.ID), nil), "id", intToString(created.ID))
	deleteRR := httptest.NewRecorder()
	h.deleteFeed(deleteRR, deleteReq)
	if deleteRR.Code != http.StatusNoContent {
		t.Fatalf("expected delete status %d, got %d", http.StatusNoContent, deleteRR.Code)
	}
}

func TestFeedArticlesAndSourceWebsiteHandlers(t *testing.T) {
	s := setupTestStore(t)
	h := NewHandler(s, "http://localhost:8000")

	feed := &store.Feed{
		URL:        "https://example.com/base.xml",
		Title:      "Base",
		SourceType: "website",
		UserID:     1,
	}
	if err := s.CreateFeed(feed); err != nil {
		t.Fatalf("CreateFeed: %v", err)
	}
	if err := s.UpsertArticle(&store.Article{
		FeedID:      feed.ID,
		URL:         "https://example.com/article",
		Title:       "Article",
		Content:     "Body",
		Author:      "Author",
		PublishedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		t.Fatalf("UpsertArticle: %v", err)
	}

	articlesReq := withURLParam(httptest.NewRequest(http.MethodGet, "/feeds/"+intToString(feed.ID)+"/articles?limit=5&offset=0", nil), "id", intToString(feed.ID))
	articlesRR := httptest.NewRecorder()
	h.listFeedArticles(articlesRR, articlesReq)
	if articlesRR.Code != http.StatusOK {
		t.Fatalf("expected listFeedArticles status %d, got %d", http.StatusOK, articlesRR.Code)
	}

	websiteReq := httptest.NewRequest(http.MethodPost, "/sources/website", strings.NewReader(`{"url":"https://example.com/site.xml","title":"Site Feed"}`))
	websiteRR := httptest.NewRecorder()
	h.addSourceWebsite(websiteRR, websiteReq)
	if websiteRR.Code != http.StatusCreated {
		t.Fatalf("expected addSourceWebsite status %d, got %d", http.StatusCreated, websiteRR.Code)
	}
}

func TestAIFeedProxyAndSearchErrorPaths(t *testing.T) {
	aiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ai-feed":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"summary":"ok"}`))
		case "/search":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"bad query"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer aiServer.Close()

	h := NewHandler(setupTestStore(t), aiServer.URL)
	h.searchProxyURL = aiServer.URL

	aiReq := httptest.NewRequest(http.MethodPost, "/ai-feed", strings.NewReader(`{"query":"golang"}`))
	aiRR := httptest.NewRecorder()
	h.aiFeed(aiRR, aiReq)
	if aiRR.Code != http.StatusOK {
		t.Fatalf("expected aiFeed status %d, got %d", http.StatusOK, aiRR.Code)
	}

	searchReq := httptest.NewRequest(http.MethodGet, "/search?q=test", nil)
	searchRR := httptest.NewRecorder()
	h.search(searchRR, searchReq)
	if searchRR.Code != http.StatusBadRequest {
		t.Fatalf("expected proxied search status %d, got %d", http.StatusBadRequest, searchRR.Code)
	}
}

func TestReadLaterRecentlyReadFavoritesAndFeedTreeHandlers(t *testing.T) {
	s := setupTestStore(t)
	h := NewHandler(s, "http://localhost:8000")

	root, err := s.GetOrCreateFolder(1, "Root", nil)
	if err != nil {
		t.Fatalf("GetOrCreateFolder: %v", err)
	}
	feed := &store.Feed{
		URL:        "https://example.com/tree.xml",
		Title:      "Tree",
		SourceType: "website",
		FolderID:   &root.ID,
		UserID:     1,
	}
	if err := s.CreateFeed(feed); err != nil {
		t.Fatalf("CreateFeed: %v", err)
	}
	if err := s.UpsertArticle(&store.Article{
		FeedID:      feed.ID,
		URL:         "https://example.com/item",
		Title:       "Item",
		Content:     "Body",
		Author:      "Author",
		PublishedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		t.Fatalf("UpsertArticle: %v", err)
	}
	articles, err := s.ListArticles(feed.ID, 10, 0)
	if err != nil || len(articles) == 0 {
		t.Fatalf("ListArticles for article id lookup: %v %#v", err, articles)
	}
	articleID := articles[0].ID

	addReadLaterReq := httptest.NewRequest(http.MethodPost, "/read-later", strings.NewReader(`{"article_id":`+intToString(articleID)+`}`))
	addReadLaterRR := httptest.NewRecorder()
	h.addReadLater(addReadLaterRR, addReadLaterReq)
	if addReadLaterRR.Code != http.StatusCreated {
		t.Fatalf("expected addReadLater status %d, got %d", http.StatusCreated, addReadLaterRR.Code)
	}

	listReadLaterReq := httptest.NewRequest(http.MethodGet, "/read-later", nil)
	listReadLaterRR := httptest.NewRecorder()
	h.listReadLater(listReadLaterRR, listReadLaterReq)
	if listReadLaterRR.Code != http.StatusOK {
		t.Fatalf("expected listReadLater status %d, got %d", http.StatusOK, listReadLaterRR.Code)
	}

	deleteReadLaterReq := httptest.NewRequest(http.MethodDelete, "/read-later?article_id="+intToString(articleID), nil)
	deleteReadLaterRR := httptest.NewRecorder()
	h.deleteReadLater(deleteReadLaterRR, deleteReadLaterReq)
	if deleteReadLaterRR.Code != http.StatusNoContent {
		t.Fatalf("expected deleteReadLater status %d, got %d", http.StatusNoContent, deleteReadLaterRR.Code)
	}

	addRecentlyReadReq := httptest.NewRequest(http.MethodPost, "/recently-read", strings.NewReader(`{"article_id":`+intToString(articleID)+`}`))
	addRecentlyReadRR := httptest.NewRecorder()
	h.addRecentlyRead(addRecentlyReadRR, addRecentlyReadReq)
	if addRecentlyReadRR.Code != http.StatusCreated {
		t.Fatalf("expected addRecentlyRead status %d, got %d", http.StatusCreated, addRecentlyReadRR.Code)
	}

	listRecentlyReadReq := httptest.NewRequest(http.MethodGet, "/recently-read", nil)
	listRecentlyReadRR := httptest.NewRecorder()
	h.listRecentlyRead(listRecentlyReadRR, listRecentlyReadReq)
	if listRecentlyReadRR.Code != http.StatusOK {
		t.Fatalf("expected listRecentlyRead status %d, got %d", http.StatusOK, listRecentlyReadRR.Code)
	}

	addFavoriteReq := httptest.NewRequest(http.MethodPost, "/favorites", strings.NewReader(`{"entity_type":"feed","entity_id":`+intToString(feed.ID)+`}`))
	addFavoriteRR := httptest.NewRecorder()
	h.addFavorite(addFavoriteRR, addFavoriteReq)
	if addFavoriteRR.Code != http.StatusCreated {
		t.Fatalf("expected addFavorite status %d, got %d", http.StatusCreated, addFavoriteRR.Code)
	}

	listFavoritesReq := httptest.NewRequest(http.MethodGet, "/favorites", nil)
	listFavoritesRR := httptest.NewRecorder()
	h.listFavorites(listFavoritesRR, listFavoritesReq)
	if listFavoritesRR.Code != http.StatusOK {
		t.Fatalf("expected listFavorites status %d, got %d", http.StatusOK, listFavoritesRR.Code)
	}

	deleteFavoriteReq := httptest.NewRequest(http.MethodDelete, "/favorites?entity_type=feed&entity_id="+intToString(feed.ID), nil)
	deleteFavoriteRR := httptest.NewRecorder()
	h.deleteFavorite(deleteFavoriteRR, deleteFavoriteReq)
	if deleteFavoriteRR.Code != http.StatusNoContent {
		t.Fatalf("expected deleteFavorite status %d, got %d", http.StatusNoContent, deleteFavoriteRR.Code)
	}

	feedTreeReq := httptest.NewRequest(http.MethodGet, "/feeds/tree", nil)
	feedTreeRR := httptest.NewRecorder()
	h.feedTree(feedTreeRR, feedTreeReq)
	if feedTreeRR.Code != http.StatusOK {
		t.Fatalf("expected feedTree status %d, got %d", http.StatusOK, feedTreeRR.Code)
	}
}

func withURLParam(req *http.Request, key string, value string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, value)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func intToString(v int64) string {
	return strconv.FormatInt(v, 10)
}
