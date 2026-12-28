package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"rss-reader/backend/internal/ai"
	"rss-reader/backend/internal/store"
)

func TestFeedAndFolderRoutesCRUDAndListing(t *testing.T) {
	h, st := setupHandlerForOPMLTests(t)
	router := chi.NewRouter()
	h.RegisterRoutes(router)

	createFolderReq := httptest.NewRequest(http.MethodPost, "/api/folders", strings.NewReader(`{"name":"Tech"}`))
	createFolderRR := httptest.NewRecorder()
	router.ServeHTTP(createFolderRR, createFolderReq)
	if createFolderRR.Code != http.StatusCreated {
		t.Fatalf("expected create folder status %d, got %d body=%s", http.StatusCreated, createFolderRR.Code, createFolderRR.Body.String())
	}

	createFeedReq := httptest.NewRequest(http.MethodPost, "/api/feeds", strings.NewReader(`{"url":"https://example.com/rss.xml","title":"Example Feed","source_type":"website"}`))
	createFeedReq.Header.Set("X-User-ID", "42")
	createFeedRR := httptest.NewRecorder()
	router.ServeHTTP(createFeedRR, createFeedReq)
	if createFeedRR.Code != http.StatusCreated {
		t.Fatalf("expected create feed status %d, got %d body=%s", http.StatusCreated, createFeedRR.Code, createFeedRR.Body.String())
	}
	var createdFeed store.Feed
	if err := json.Unmarshal(createFeedRR.Body.Bytes(), &createdFeed); err != nil {
		t.Fatalf("unmarshal create feed response: %v", err)
	}

	listFeedsReq := httptest.NewRequest(http.MethodGet, "/api/feeds", nil)
	listFeedsRR := httptest.NewRecorder()
	router.ServeHTTP(listFeedsRR, listFeedsReq)
	if listFeedsRR.Code != http.StatusOK {
		t.Fatalf("expected list feeds status %d, got %d", http.StatusOK, listFeedsRR.Code)
	}

	var feeds []store.Feed
	if err := json.Unmarshal(listFeedsRR.Body.Bytes(), &feeds); err != nil {
		t.Fatal(err)
	}
	if createdFeed.UserID != 1 || len(feeds) != 1 || feeds[0].ID != createdFeed.ID {
		t.Fatalf("expected one shared demo feed, got %+v and %+v", createdFeed, feeds)
	}

	getFeedReq := httptest.NewRequest(http.MethodGet, "/api/feeds/"+strconv.FormatInt(createdFeed.ID, 10), nil)
	getFeedRR := httptest.NewRecorder()
	router.ServeHTTP(getFeedRR, getFeedReq)
	if getFeedRR.Code != http.StatusOK {
		t.Fatalf("expected get feed status %d, got %d", http.StatusOK, getFeedRR.Code)
	}

	updateFeedReq := httptest.NewRequest(http.MethodPut, "/api/feeds/"+strconv.FormatInt(createdFeed.ID, 10), strings.NewReader(`{"url":"https://example.com/new.xml","title":"Updated","source_type":"website"}`))
	updateFeedRR := httptest.NewRecorder()
	router.ServeHTTP(updateFeedRR, updateFeedReq)
	if updateFeedRR.Code != http.StatusOK {
		t.Fatalf("expected update feed status %d, got %d", http.StatusOK, updateFeedRR.Code)
	}

	listFoldersReq := httptest.NewRequest(http.MethodGet, "/api/folders", nil)
	listFoldersRR := httptest.NewRecorder()
	router.ServeHTTP(listFoldersRR, listFoldersReq)
	if listFoldersRR.Code != http.StatusOK {
		t.Fatalf("expected list folders status %d, got %d", http.StatusOK, listFoldersRR.Code)
	}

	feedID := createdFeed.ID
	if err := st.UpsertArticle(&store.Article{
		FeedID:      feedID,
		URL:         "https://example.com/article",
		Title:       "Article",
		Content:     "Body",
		Author:      "Author",
		PublishedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		t.Fatalf("seed article: %v", err)
	}

	listArticlesReq := httptest.NewRequest(http.MethodGet, "/api/feeds/"+strconv.FormatInt(feedID, 10)+"/articles?limit=10&offset=0", nil)
	listArticlesRR := httptest.NewRecorder()
	router.ServeHTTP(listArticlesRR, listArticlesReq)
	if listArticlesRR.Code != http.StatusOK {
		t.Fatalf("expected list articles status %d, got %d", http.StatusOK, listArticlesRR.Code)
	}

	refreshReq := httptest.NewRequest(http.MethodPost, "/api/feeds/"+strconv.FormatInt(feedID, 10)+"/refresh", nil)
	refreshRR := httptest.NewRecorder()
	router.ServeHTTP(refreshRR, refreshReq)
	if refreshRR.Code != http.StatusOK {
		t.Fatalf("expected refresh status %d, got %d body=%s", http.StatusOK, refreshRR.Code, refreshRR.Body.String())
	}

	treeReq := httptest.NewRequest(http.MethodGet, "/api/feeds/tree", nil)
	treeRR := httptest.NewRecorder()
	router.ServeHTTP(treeRR, treeReq)
	if treeRR.Code != http.StatusOK {
		t.Fatalf("expected feed tree status %d, got %d", http.StatusOK, treeRR.Code)
	}

	myFeedReq := httptest.NewRequest(http.MethodGet, "/api/my-feed?limit=10&offset=0", nil)
	myFeedRR := httptest.NewRecorder()
	router.ServeHTTP(myFeedRR, myFeedReq)
	if myFeedRR.Code != http.StatusOK {
		t.Fatalf("expected my-feed status %d, got %d", http.StatusOK, myFeedRR.Code)
	}

	deleteFeedReq := httptest.NewRequest(http.MethodDelete, "/api/feeds/"+strconv.FormatInt(feedID, 10), nil)
	deleteFeedRR := httptest.NewRecorder()
	router.ServeHTTP(deleteFeedRR, deleteFeedReq)
	if deleteFeedRR.Code != http.StatusNoContent {
		t.Fatalf("expected delete feed status %d, got %d", http.StatusNoContent, deleteFeedRR.Code)
	}
}

func TestSourceReadLaterRecentlyReadFavoritesAndAIErrorRoutes(t *testing.T) {
	h, st := setupHandlerForOPMLTests(t)
	router := chi.NewRouter()
	h.RegisterRoutes(router)

	addWebsiteReq := httptest.NewRequest(http.MethodPost, "/api/sources/website", strings.NewReader(`{"url":"::invalid-url::"}`))
	addWebsiteRR := httptest.NewRecorder()
	router.ServeHTTP(addWebsiteRR, addWebsiteReq)
	if addWebsiteRR.Code != http.StatusCreated {
		t.Fatalf("expected add website status %d, got %d body=%s", http.StatusCreated, addWebsiteRR.Code, addWebsiteRR.Body.String())
	}

	feed := &store.Feed{
		URL:        "https://example.com/source.xml",
		Title:      "Source",
		SourceType: "website",
		UserID:     1,
	}
	if err := st.CreateFeed(feed); err != nil {
		t.Fatalf("CreateFeed: %v", err)
	}
	if err := st.UpsertArticle(&store.Article{
		FeedID:      feed.ID,
		URL:         "https://example.com/article-rl",
		Title:       "Read Later Item",
		Content:     "Body",
		Author:      "Author",
		PublishedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		t.Fatalf("seed article for read-later: %v", err)
	}
	articles, err := st.ListArticles(feed.ID, 10, 0)
	if err != nil || len(articles) == 0 {
		t.Fatalf("seeded article lookup: %v %#v", err, articles)
	}
	articleID := articles[0].ID

	addReadLaterReq := httptest.NewRequest(http.MethodPost, "/api/read-later", strings.NewReader(`{"article_id":`+strconv.FormatInt(articleID, 10)+`}`))
	addReadLaterRR := httptest.NewRecorder()
	router.ServeHTTP(addReadLaterRR, addReadLaterReq)
	if addReadLaterRR.Code != http.StatusCreated {
		t.Fatalf("expected add read-later status %d, got %d", http.StatusCreated, addReadLaterRR.Code)
	}

	listReadLaterReq := httptest.NewRequest(http.MethodGet, "/api/read-later", nil)
	listReadLaterRR := httptest.NewRecorder()
	router.ServeHTTP(listReadLaterRR, listReadLaterReq)
	if listReadLaterRR.Code != http.StatusOK {
		t.Fatalf("expected list read-later status %d, got %d", http.StatusOK, listReadLaterRR.Code)
	}

	removeReadLaterReq := httptest.NewRequest(http.MethodDelete, "/api/read-later/"+strconv.FormatInt(articleID, 10), nil)
	removeReadLaterRR := httptest.NewRecorder()
	router.ServeHTTP(removeReadLaterRR, removeReadLaterReq)
	if removeReadLaterRR.Code != http.StatusNoContent {
		t.Fatalf("expected remove read-later status %d, got %d", http.StatusNoContent, removeReadLaterRR.Code)
	}

	recordReadReq := httptest.NewRequest(http.MethodPost, "/api/recently-read", strings.NewReader(`{"article_id":`+strconv.FormatInt(articleID, 10)+`}`))
	recordReadRR := httptest.NewRecorder()
	router.ServeHTTP(recordReadRR, recordReadReq)
	if recordReadRR.Code != http.StatusCreated {
		t.Fatalf("expected record recently-read status %d, got %d", http.StatusCreated, recordReadRR.Code)
	}

	listRecentlyReadReq := httptest.NewRequest(http.MethodGet, "/api/recently-read", nil)
	listRecentlyReadRR := httptest.NewRecorder()
	router.ServeHTTP(listRecentlyReadRR, listRecentlyReadReq)
	if listRecentlyReadRR.Code != http.StatusOK {
		t.Fatalf("expected list recently-read status %d, got %d", http.StatusOK, listRecentlyReadRR.Code)
	}

	addFavoriteReq := httptest.NewRequest(http.MethodPost, "/api/favorites", strings.NewReader(`{"entity_type":"feed","entity_id":`+strconv.FormatInt(feed.ID, 10)+`}`))
	addFavoriteRR := httptest.NewRecorder()
	router.ServeHTTP(addFavoriteRR, addFavoriteReq)
	if addFavoriteRR.Code != http.StatusCreated {
		t.Fatalf("expected add favorite status %d, got %d", http.StatusCreated, addFavoriteRR.Code)
	}

	listFavoritesReq := httptest.NewRequest(http.MethodGet, "/api/favorites", nil)
	listFavoritesRR := httptest.NewRecorder()
	router.ServeHTTP(listFavoritesRR, listFavoritesReq)
	if listFavoritesRR.Code != http.StatusOK {
		t.Fatalf("expected list favorites status %d, got %d", http.StatusOK, listFavoritesRR.Code)
	}

	removeFavoriteReq := httptest.NewRequest(http.MethodDelete, "/api/favorites/feed/"+strconv.FormatInt(feed.ID, 10), nil)
	removeFavoriteRR := httptest.NewRecorder()
	router.ServeHTTP(removeFavoriteRR, removeFavoriteReq)
	if removeFavoriteRR.Code != http.StatusNoContent {
		t.Fatalf("expected remove favorite status %d, got %d", http.StatusNoContent, removeFavoriteRR.Code)
	}

	createAIFeedReq := httptest.NewRequest(http.MethodPost, "/api/ai-feed", strings.NewReader(`{"query":"golang"}`))
	createAIFeedRR := httptest.NewRecorder()
	router.ServeHTTP(createAIFeedRR, createAIFeedReq)
	if createAIFeedRR.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected create ai-feed status %d when AI client missing, got %d", http.StatusServiceUnavailable, createAIFeedRR.Code)
	}

	searchReq := httptest.NewRequest(http.MethodGet, "/api/search?q=golang", nil)
	searchRR := httptest.NewRecorder()
	router.ServeHTTP(searchRR, searchReq)
	if searchRR.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected search status %d when AI client missing, got %d", http.StatusServiceUnavailable, searchRR.Code)
	}

	listAIFeedsReq := httptest.NewRequest(http.MethodGet, "/api/ai-feeds", nil)
	listAIFeedsRR := httptest.NewRecorder()
	router.ServeHTTP(listAIFeedsRR, listAIFeedsReq)
	if listAIFeedsRR.Code != http.StatusOK {
		t.Fatalf("expected list ai-feeds status %d, got %d", http.StatusOK, listAIFeedsRR.Code)
	}
}

func TestHelperFunctions(t *testing.T) {
	if _, err := parseID("abc"); err == nil {
		t.Fatal("expected parseID to fail for non-numeric input")
	}
	if got, err := parseID("123"); err != nil || got != 123 {
		t.Fatalf("expected parseID(123) to succeed, got %d, err=%v", got, err)
	}

	rr := httptest.NewRecorder()
	writeJSON(rr, http.StatusAccepted, nil)
	if rr.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, rr.Code)
	}
	if strings.TrimSpace(rr.Body.String()) != "[]" {
		t.Fatalf("expected nil payload to serialize as empty list, got %q", rr.Body.String())
	}

	errRR := httptest.NewRecorder()
	writeError(errRR, http.StatusBadRequest, "bad input")
	if errRR.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, errRR.Code)
	}
	if !strings.Contains(errRR.Body.String(), "bad input") {
		t.Fatalf("expected error message in body, got %q", errRR.Body.String())
	}

	if got := defaultUserID(); got != 1 {
		t.Fatalf("expected default user id 1, got %d", got)
	}
}

func TestDeleteFolderAddRedditAndAddGoogleNewsPaths(t *testing.T) {
	h, st := setupHandlerForOPMLTests(t)
	router := chi.NewRouter()
	h.RegisterRoutes(router)

	folder := &store.Folder{Name: "ToDelete", UserID: 1}
	if err := st.CreateFolder(folder); err != nil {
		t.Fatalf("CreateFolder: %v", err)
	}

	deleteFolderReq := httptest.NewRequest(http.MethodDelete, "/api/folders/"+strconv.FormatInt(folder.ID, 10), nil)
	deleteFolderRR := httptest.NewRecorder()
	router.ServeHTTP(deleteFolderRR, deleteFolderReq)
	if deleteFolderRR.Code != http.StatusNoContent {
		t.Fatalf("expected delete folder status %d, got %d", http.StatusNoContent, deleteFolderRR.Code)
	}

	badDeleteFolderReq := httptest.NewRequest(http.MethodDelete, "/api/folders/not-a-number", nil)
	badDeleteFolderRR := httptest.NewRecorder()
	router.ServeHTTP(badDeleteFolderRR, badDeleteFolderReq)
	if badDeleteFolderRR.Code != http.StatusBadRequest {
		t.Fatalf("expected invalid delete folder status %d, got %d", http.StatusBadRequest, badDeleteFolderRR.Code)
	}

	missingSubredditReq := httptest.NewRequest(http.MethodPost, "/api/sources/reddit", strings.NewReader(`{}`))
	missingSubredditRR := httptest.NewRecorder()
	router.ServeHTTP(missingSubredditRR, missingSubredditReq)
	if missingSubredditRR.Code != http.StatusBadRequest {
		t.Fatalf("expected missing subreddit status %d, got %d", http.StatusBadRequest, missingSubredditRR.Code)
	}

	addRedditReq := httptest.NewRequest(http.MethodPost, "/api/sources/reddit", strings.NewReader(`{"subreddit":"  r/golang  "}`))
	addRedditRR := httptest.NewRecorder()
	router.ServeHTTP(addRedditRR, addRedditReq)
	if addRedditRR.Code != http.StatusCreated {
		t.Fatalf("expected add reddit status %d, got %d body=%s", http.StatusCreated, addRedditRR.Code, addRedditRR.Body.String())
	}

	var reddit store.Feed
	if err := json.Unmarshal(addRedditRR.Body.Bytes(), &reddit); err != nil {
		t.Fatal(err)
	}
	if reddit.URL != "https://www.reddit.com/r/golang.rss" || reddit.Title != "r/golang" || reddit.SourceType != "reddit" {
		t.Errorf("unexpected subreddit feed: %+v", reddit)
	}

	missingTopicReq := httptest.NewRequest(http.MethodPost, "/api/sources/google-news", strings.NewReader(`{}`))
	missingTopicRR := httptest.NewRecorder()
	router.ServeHTTP(missingTopicRR, missingTopicReq)
	if missingTopicRR.Code != http.StatusBadRequest {
		t.Fatalf("expected missing topic status %d, got %d", http.StatusBadRequest, missingTopicRR.Code)
	}

	addGoogleReq := httptest.NewRequest(http.MethodPost, "/api/sources/google-news", strings.NewReader(`{"topic":"ai safety & policy"}`))
	addGoogleRR := httptest.NewRecorder()
	router.ServeHTTP(addGoogleRR, addGoogleReq)
	if addGoogleRR.Code != http.StatusCreated {
		t.Fatalf("expected add google-news status %d, got %d body=%s", http.StatusCreated, addGoogleRR.Code, addGoogleRR.Body.String())
	}
	var news store.Feed
	if err := json.Unmarshal(addGoogleRR.Body.Bytes(), &news); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(news.URL)
	if err != nil || u.Query().Get("q") != "ai safety & policy" || news.SourceType != "google_news" {
		t.Errorf("unexpected Google News feed: %+v", news)
	}
}

func TestFetchAndStoreArticlesBranches(t *testing.T) {
	h, st := setupHandlerForOPMLTests(t)

	feed := &store.Feed{
		URL:        "https://example.com/rss.xml",
		Title:      "Seed",
		SourceType: "website",
		UserID:     1,
	}
	if err := st.CreateFeed(feed); err != nil {
		t.Fatalf("CreateFeed: %v", err)
	}

	fetchErrorCount := h.fetchAndStoreArticles(feed.ID, "://bad-url")
	if fetchErrorCount != 0 {
		t.Fatalf("expected zero articles on fetch failure, got %d", fetchErrorCount)
	}

	rssServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<?xml version="1.0"?>
<rss version="2.0">
  <channel>
    <title>Local Feed</title>
    <item>
      <title>Article 1</title>
      <link>https://example.com/a1</link>
      <description>desc</description>
      <pubDate>Mon, 02 Jan 2006 15:04:05 MST</pubDate>
    </item>
  </channel>
</rss>`))
	}))
	defer rssServer.Close()

	upsertErrorCount := h.fetchAndStoreArticles(9999999, rssServer.URL)
	if upsertErrorCount != 0 {
		t.Fatalf("expected zero articles when upsert fails, got %d", upsertErrorCount)
	}

	successCount := h.fetchAndStoreArticles(feed.ID, rssServer.URL)
	if successCount != 1 {
		t.Fatalf("expected one stored article, got %d", successCount)
	}
	articles, err := st.ListArticles(feed.ID, 10, 0)
	if err != nil {
		t.Fatalf("ListArticles: %v", err)
	}
	if len(articles) != 1 {
		t.Fatalf("expected one article in DB, got %d", len(articles))
	}
}

func TestCreateAIFeedAndSearchSuccessAndErrorBranches(t *testing.T) {
	aiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ai/feed":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"summary":"ok","query":"golang","sources":[]}`))
		case "/search":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"title":"Result","url":"https://example.com","content":"Body","score":0.9}]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer aiServer.Close()

	h, _ := setupHandlerForOPMLTests(t)
	h.aiClient = ai.NewClient(aiServer.URL)

	router := chi.NewRouter()
	h.RegisterRoutes(router)

	badAIFeedReq := httptest.NewRequest(http.MethodPost, "/api/ai-feed", strings.NewReader(`{}`))
	badAIFeedRR := httptest.NewRecorder()
	router.ServeHTTP(badAIFeedRR, badAIFeedReq)
	if badAIFeedRR.Code != http.StatusBadRequest {
		t.Fatalf("expected missing query status %d, got %d", http.StatusBadRequest, badAIFeedRR.Code)
	}

	createAIFeedReq := httptest.NewRequest(http.MethodPost, "/api/ai-feed", strings.NewReader(`{"query":"golang"}`))
	createAIFeedRR := httptest.NewRecorder()
	router.ServeHTTP(createAIFeedRR, createAIFeedReq)
	if createAIFeedRR.Code != http.StatusOK {
		t.Fatalf("expected create ai-feed status %d, got %d body=%s", http.StatusOK, createAIFeedRR.Code, createAIFeedRR.Body.String())
	}

	missingQReq := httptest.NewRequest(http.MethodGet, "/api/search", nil)
	missingQRR := httptest.NewRecorder()
	router.ServeHTTP(missingQRR, missingQReq)
	if missingQRR.Code != http.StatusBadRequest {
		t.Fatalf("expected missing q status %d, got %d", http.StatusBadRequest, missingQRR.Code)
	}

	searchReq := httptest.NewRequest(http.MethodGet, "/api/search?q=golang&max_results=2", nil)
	searchRR := httptest.NewRecorder()
	router.ServeHTTP(searchRR, searchReq)
	if searchRR.Code != http.StatusOK {
		t.Fatalf("expected search status %d, got %d body=%s", http.StatusOK, searchRR.Code, searchRR.Body.String())
	}
}
