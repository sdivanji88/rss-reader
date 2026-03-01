package handler

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-chi/chi/v5"

	"rss-reader/backend/internal/store"
)

func TestAddOPMLImportsAndReportsSummary(t *testing.T) {
	h, st := setupHandlerForOPMLTests(t)

	opml := `<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0">
  <body>
    <outline text="Tech">
      <outline text="Feed A" type="rss" xmlUrl="https://example.com/feed-a.xml" />
      <outline text="Feed A Duplicate" type="rss" xmlUrl="https://example.com/feed-a.xml" />
    </outline>
    <outline text="Invalid Feed" type="rss" xmlUrl="ftp://example.com/bad.xml" />
  </body>
</opml>`

	req := multipartRequest(t, "/api/sources/opml", map[string]string{
		"target_mode": "none",
	}, "feeds.opml", opml)
	rr := httptest.NewRecorder()

	router := chi.NewRouter()
	h.RegisterRoutes(router)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d with body: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	var got struct {
		Summary struct {
			Created           int `json:"created"`
			SkippedDuplicates int `json:"skipped_duplicates"`
			Invalid           int `json:"invalid"`
			Failed            int `json:"failed"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if got.Summary.Created != 1 || got.Summary.SkippedDuplicates != 1 || got.Summary.Invalid != 1 || got.Summary.Failed != 0 {
		t.Fatalf("unexpected summary: %#v", got.Summary)
	}

	feeds, err := st.ListFeeds(1)
	if err != nil {
		t.Fatalf("ListFeeds: %v", err)
	}
	if len(feeds) != 1 {
		t.Fatalf("expected one feed to be created, got %d", len(feeds))
	}
	if feeds[0].FolderID == nil {
		t.Fatal("expected imported feed to be assigned to OPML folder")
	}
}

func TestAddOPMLTargetModeNewAssignsBaseFolder(t *testing.T) {
	h, st := setupHandlerForOPMLTests(t)

	opml := `<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0">
  <body>
    <outline text="Feed B" type="rss" xmlUrl="https://example.com/feed-b.xml" />
  </body>
</opml>`

	req := multipartRequest(t, "/api/sources/opml", map[string]string{
		"target_mode":     "new",
		"new_folder_name": "Imported Feeds",
	}, "feeds.opml", opml)
	rr := httptest.NewRecorder()

	router := chi.NewRouter()
	h.RegisterRoutes(router)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d with body: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	feeds, err := st.ListFeeds(1)
	if err != nil {
		t.Fatalf("ListFeeds: %v", err)
	}
	if len(feeds) != 1 {
		t.Fatalf("expected one feed to be created, got %d", len(feeds))
	}
	if feeds[0].FolderID == nil {
		t.Fatal("expected feed to be assigned to new base folder")
	}

	folders, err := st.ListFolders(1)
	if err != nil {
		t.Fatalf("ListFolders: %v", err)
	}
	found := false
	for _, folder := range folders {
		if folder.Name == "Imported Feeds" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected Imported Feeds folder to be created")
	}
}

func TestAddOPMLRequiresFile(t *testing.T) {
	h, _ := setupHandlerForOPMLTests(t)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("target_mode", "none"); err != nil {
		t.Fatalf("write field: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/sources/opml", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rr := httptest.NewRecorder()

	router := chi.NewRouter()
	h.RegisterRoutes(router)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d with body: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestAddOPMLTargetModeExistingRejectsInvalidFolderID(t *testing.T) {
	h, _ := setupHandlerForOPMLTests(t)
	opml := `<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0"><body><outline text="Feed" type="rss" xmlUrl="https://example.com/feed.xml" /></body></opml>`

	req := multipartRequest(t, "/api/sources/opml", map[string]string{
		"target_mode": "existing",
		"folder_id":   "abc",
	}, "feeds.opml", opml)
	rr := httptest.NewRecorder()

	router := chi.NewRouter()
	h.RegisterRoutes(router)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d with body: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestAddOPMLTargetModeNewRequiresFolderName(t *testing.T) {
	h, _ := setupHandlerForOPMLTests(t)
	opml := `<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0"><body><outline text="Feed" type="rss" xmlUrl="https://example.com/feed.xml" /></body></opml>`

	req := multipartRequest(t, "/api/sources/opml", map[string]string{
		"target_mode": "new",
	}, "feeds.opml", opml)
	rr := httptest.NewRecorder()

	router := chi.NewRouter()
	h.RegisterRoutes(router)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d with body: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestAddOPMLSkipsAlreadyFollowedFeeds(t *testing.T) {
	h, st := setupHandlerForOPMLTests(t)

	existing := &store.Feed{
		URL:        "https://example.com/existing.xml",
		Title:      "Existing",
		SourceType: "website",
		UserID:     1,
	}
	if err := st.CreateFeed(existing); err != nil {
		t.Fatalf("create existing feed: %v", err)
	}

	opml := `<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0">
  <body>
    <outline text="Already Added" type="rss" xmlUrl="https://example.com/existing.xml" />
    <outline text="New Feed" type="rss" xmlUrl="https://example.com/new.xml" />
  </body>
</opml>`

	req := multipartRequest(t, "/api/sources/opml", map[string]string{
		"target_mode": "none",
	}, "feeds.opml", opml)
	rr := httptest.NewRecorder()

	router := chi.NewRouter()
	h.RegisterRoutes(router)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d with body: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	var got struct {
		Summary struct {
			Created           int `json:"created"`
			SkippedDuplicates int `json:"skipped_duplicates"`
			Invalid           int `json:"invalid"`
			Failed            int `json:"failed"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if got.Summary.Created != 1 || got.Summary.SkippedDuplicates != 1 || got.Summary.Invalid != 0 || got.Summary.Failed != 0 {
		t.Fatalf("unexpected summary: %#v", got.Summary)
	}

	feeds, err := st.ListFeeds(1)
	if err != nil {
		t.Fatalf("ListFeeds: %v", err)
	}
	if len(feeds) != 2 {
		t.Fatalf("expected two total feeds after import, got %d", len(feeds))
	}
}

func TestAddOPMLRejectsInvalidTargetMode(t *testing.T) {
	h, _ := setupHandlerForOPMLTests(t)
	opml := `<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0"><body><outline text="Feed" type="rss" xmlUrl="https://example.com/feed.xml" /></body></opml>`

	req := multipartRequest(t, "/api/sources/opml", map[string]string{
		"target_mode": "invalid-mode",
	}, "feeds.opml", opml)
	rr := httptest.NewRecorder()

	router := chi.NewRouter()
	h.RegisterRoutes(router)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d with body: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestAddOPMLTargetModeExistingWithoutFolderIDDefaultsToNoBaseFolder(t *testing.T) {
	h, st := setupHandlerForOPMLTests(t)
	opml := `<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0">
  <body>
    <outline text="Folder A">
      <outline text="Feed" type="rss" xmlUrl="https://example.com/feed-x.xml" />
    </outline>
  </body>
</opml>`

	req := multipartRequest(t, "/api/sources/opml", map[string]string{
		"target_mode": "existing",
	}, "feeds.opml", opml)
	rr := httptest.NewRecorder()

	router := chi.NewRouter()
	h.RegisterRoutes(router)
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d with body: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	feeds, err := st.ListFeeds(1)
	if err != nil {
		t.Fatalf("ListFeeds: %v", err)
	}
	if len(feeds) != 1 {
		t.Fatalf("expected one imported feed, got %d", len(feeds))
	}
	if feeds[0].FolderID == nil {
		t.Fatal("expected feed to be assigned folder from OPML path")
	}
}

func setupHandlerForOPMLTests(t *testing.T) (*Handler, *store.Store) {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := store.New(dbPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() {
		_ = st.Close()
		_ = os.Remove(dbPath)
	})

	return New(st, nil), st
}

func multipartRequest(t *testing.T, path string, fields map[string]string, fileName string, fileContents string) *http.Request {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for k, v := range fields {
		if err := writer.WriteField(k, v); err != nil {
			t.Fatalf("write field %s: %v", k, err)
		}
	}
	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write([]byte(fileContents)); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}
