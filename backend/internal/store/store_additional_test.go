package store

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestFeedCRUDAndListGetUpdateDelete(t *testing.T) {
	s := newTestStore(t)

	feed := &Feed{
		URL:        "https://example.com/rss.xml",
		Title:      "Initial",
		SourceType: "website",
		UserID:     1,
	}
	if err := s.CreateFeed(feed); err != nil {
		t.Fatalf("CreateFeed: %v", err)
	}
	if feed.ID == 0 {
		t.Fatal("expected created feed ID")
	}

	got, err := s.GetFeed(feed.ID)
	if err != nil {
		t.Fatalf("GetFeed: %v", err)
	}
	if got == nil || got.URL != feed.URL {
		t.Fatalf("unexpected feed from GetFeed: %#v", got)
	}

	feed.Title = "Updated"
	if err := s.UpdateFeed(feed); err != nil {
		t.Fatalf("UpdateFeed: %v", err)
	}

	feeds, err := s.ListFeeds(1)
	if err != nil {
		t.Fatalf("ListFeeds: %v", err)
	}
	if len(feeds) != 1 || feeds[0].Title != "Updated" {
		t.Fatalf("unexpected ListFeeds result: %#v", feeds)
	}

	if err := s.DeleteFeed(feed.ID); err != nil {
		t.Fatalf("DeleteFeed: %v", err)
	}
	afterDelete, err := s.GetFeed(feed.ID)
	if err != nil {
		t.Fatalf("GetFeed after delete: %v", err)
	}
	if afterDelete != nil {
		t.Fatalf("expected nil feed after delete, got %#v", afterDelete)
	}
}

func TestFolderCRUDAndList(t *testing.T) {
	s := newTestStore(t)

	root := &Folder{Name: "Root", UserID: 1}
	if err := s.CreateFolder(root); err != nil {
		t.Fatalf("CreateFolder root: %v", err)
	}
	child := &Folder{Name: "Child", ParentID: &root.ID, UserID: 1}
	if err := s.CreateFolder(child); err != nil {
		t.Fatalf("CreateFolder child: %v", err)
	}

	folders, err := s.ListFolders(1)
	if err != nil {
		t.Fatalf("ListFolders: %v", err)
	}
	if len(folders) != 2 {
		t.Fatalf("expected two folders, got %d", len(folders))
	}

	if err := s.DeleteFolder(child.ID); err != nil {
		t.Fatalf("DeleteFolder child: %v", err)
	}
	folders, err = s.ListFolders(1)
	if err != nil {
		t.Fatalf("ListFolders after delete: %v", err)
	}
	if len(folders) != 1 || folders[0].ID != root.ID {
		t.Fatalf("unexpected folders after delete: %#v", folders)
	}
}

func TestArticlesUpsertListAndRecentArticles(t *testing.T) {
	s := newTestStore(t)
	feedOne := createFeedForUser(t, s, 1, "https://example.com/one.xml")
	feedTwo := createFeedForUser(t, s, 1, "https://example.com/two.xml")
	_ = createFeedForUser(t, s, 2, "https://example.com/other-user.xml")

	a1 := &Article{
		FeedID:      feedOne.ID,
		URL:         "https://example.com/a1",
		Title:       "A1",
		Content:     "old",
		Author:      "Author",
		PublishedAt: "2026-01-01T00:00:00Z",
	}
	if err := s.UpsertArticle(a1); err != nil {
		t.Fatalf("UpsertArticle a1: %v", err)
	}
	// Upsert same URL should update mutable fields.
	a1Update := &Article{
		FeedID:      feedOne.ID,
		URL:         "https://example.com/a1",
		Title:       "A1 Updated",
		Content:     "new",
		Author:      "New Author",
		PublishedAt: "2026-01-01T00:00:00Z",
	}
	if err := s.UpsertArticle(a1Update); err != nil {
		t.Fatalf("UpsertArticle update: %v", err)
	}
	a2 := &Article{
		FeedID:      feedTwo.ID,
		URL:         "https://example.com/a2",
		Title:       "A2",
		Content:     "body",
		Author:      "Author",
		PublishedAt: "2026-01-02T00:00:00Z",
	}
	if err := s.UpsertArticle(a2); err != nil {
		t.Fatalf("UpsertArticle a2: %v", err)
	}

	feedOneArticles, err := s.ListArticles(feedOne.ID, -1, 0)
	if err != nil {
		t.Fatalf("ListArticles: %v", err)
	}
	if len(feedOneArticles) != 1 || feedOneArticles[0].Title != "A1 Updated" {
		t.Fatalf("expected upserted article update, got %#v", feedOneArticles)
	}

	recent, err := s.RecentArticles(1, 10, 0)
	if err != nil {
		t.Fatalf("RecentArticles: %v", err)
	}
	if len(recent) != 2 {
		t.Fatalf("expected two recent articles for user 1, got %d", len(recent))
	}
	if recent[0].Title != "A2" {
		t.Fatalf("expected newest article first, got %#v", recent)
	}
}

func TestReadLaterAndFavoritesLifecycles(t *testing.T) {
	s := newTestStore(t)
	feed := createFeedForUser(t, s, 1, "https://example.com/rss.xml")
	articleID := createArticleForFeed(t, s, feed.ID, "https://example.com/article")

	if err := s.AddReadLater(1, articleID); err != nil {
		t.Fatalf("AddReadLater: %v", err)
	}
	// Duplicate add should be ignored.
	if err := s.AddReadLater(1, articleID); err != nil {
		t.Fatalf("AddReadLater duplicate: %v", err)
	}
	readLaterItems, err := s.ListReadLater(1)
	if err != nil {
		t.Fatalf("ListReadLater: %v", err)
	}
	if len(readLaterItems) != 1 || readLaterItems[0].Article == nil {
		t.Fatalf("unexpected read later items: %#v", readLaterItems)
	}

	if err := s.RemoveReadLater(1, articleID); err != nil {
		t.Fatalf("RemoveReadLater: %v", err)
	}
	readLaterItems, err = s.ListReadLater(1)
	if err != nil {
		t.Fatalf("ListReadLater after remove: %v", err)
	}
	if len(readLaterItems) != 0 {
		t.Fatalf("expected read later to be empty, got %#v", readLaterItems)
	}

	if err := s.AddFavorite(1, "feed", feed.ID); err != nil {
		t.Fatalf("AddFavorite: %v", err)
	}
	if err := s.AddFavorite(1, "feed", feed.ID); err != nil {
		t.Fatalf("AddFavorite duplicate: %v", err)
	}
	favorites, err := s.ListFavorites(1)
	if err != nil {
		t.Fatalf("ListFavorites: %v", err)
	}
	if len(favorites) != 1 {
		t.Fatalf("expected one favorite, got %d", len(favorites))
	}

	if err := s.RemoveFavorite(1, "feed", feed.ID); err != nil {
		t.Fatalf("RemoveFavorite: %v", err)
	}
	favorites, err = s.ListFavorites(1)
	if err != nil {
		t.Fatalf("ListFavorites after remove: %v", err)
	}
	if len(favorites) != 0 {
		t.Fatalf("expected no favorites after remove, got %#v", favorites)
	}
}

func TestBuildFeedTreeAndAIFeeds(t *testing.T) {
	s := newTestStore(t)
	root, err := s.GetOrCreateFolder(1, "Tech", nil)
	if err != nil {
		t.Fatalf("GetOrCreateFolder root: %v", err)
	}
	child, err := s.GetOrCreateFolder(1, "Go", &root.ID)
	if err != nil {
		t.Fatalf("GetOrCreateFolder child: %v", err)
	}

	foldered := &Feed{
		URL:        "https://example.com/foldered.xml",
		Title:      "Foldered",
		SourceType: "website",
		FolderID:   &child.ID,
		UserID:     1,
	}
	if err := s.CreateFeed(foldered); err != nil {
		t.Fatalf("CreateFeed foldered: %v", err)
	}
	unfoldered := &Feed{
		URL:        "https://example.com/unfoldered.xml",
		Title:      "Unfoldered",
		SourceType: "website",
		UserID:     1,
	}
	if err := s.CreateFeed(unfoldered); err != nil {
		t.Fatalf("CreateFeed unfoldered: %v", err)
	}

	tree, err := s.BuildFeedTree(1)
	if err != nil {
		t.Fatalf("BuildFeedTree: %v", err)
	}
	if len(tree) < 2 {
		t.Fatalf("expected roots to include unfoldered bucket and folder tree, got %#v", tree)
	}
	if len(tree[0].Feeds) != 1 || tree[0].Feeds[0].ID != unfoldered.ID {
		t.Fatalf("expected unfoldered feeds bucket first, got %#v", tree[0])
	}

	aiFeed := &AIFeed{
		UserID:  1,
		Query:   "golang testing",
		Filters: "{}",
		Result:  `{"summary":"ok"}`,
	}
	if err := s.CreateAIFeed(aiFeed); err != nil {
		t.Fatalf("CreateAIFeed: %v", err)
	}
	aiFeeds, err := s.ListAIFeeds(1)
	if err != nil {
		t.Fatalf("ListAIFeeds: %v", err)
	}
	if len(aiFeeds) != 1 || aiFeeds[0].Query != "golang testing" {
		t.Fatalf("unexpected AI feeds: %#v", aiFeeds)
	}
}

func TestUtilityHelpersAndDiscoverStub(t *testing.T) {
	if _, got := BuildRedditRSS("r/golang"); got != "https://www.reddit.com/r/golang.rss" {
		t.Fatalf("unexpected reddit URL: %q", got)
	}
	if _, got := BuildRedditRSS("/r/golang"); got != "https://www.reddit.com/r/golang.rss" {
		t.Fatalf("unexpected reddit URL with slash prefix: %q", got)
	}
	if got := BuildGoogleNewsRSS("ai"); !strings.Contains(got, "news.google.com/rss/search?q=ai") {
		t.Fatalf("unexpected google news URL: %q", got)
	}
	if _, err := DiscoverRSSFromURL("https://example.com"); err == nil {
		t.Fatal("expected DiscoverRSSFromURL to return guidance error")
	}
	if now() == "" {
		t.Fatal("expected now helper to return a formatted timestamp")
	}
}

func newTestStore(t *testing.T) *Store {
	t.Helper()

	s, err := New(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() {
		_ = s.Close()
	})
	return s
}

func createFeedForUser(t *testing.T, s *Store, userID int64, feedURL string) *Feed {
	t.Helper()

	if userID != 1 {
		if _, err := s.db.Exec(`INSERT OR IGNORE INTO users (id, email) VALUES (?, ?)`, userID, "user"+strconv.FormatInt(userID, 10)+"@example.com"); err != nil {
			t.Fatalf("seed user: %v", err)
		}
	}

	feed := &Feed{
		URL:        feedURL,
		Title:      "Feed " + feedURL,
		SourceType: "website",
		UserID:     userID,
	}
	if err := s.CreateFeed(feed); err != nil {
		t.Fatalf("create feed: %v", err)
	}
	return feed
}

func createArticleForFeed(t *testing.T, s *Store, feedID int64, articleURL string) int64 {
	t.Helper()

	article := &Article{
		FeedID:      feedID,
		URL:         articleURL,
		Title:       "Article " + articleURL,
		Content:     "body",
		Author:      "Author",
		PublishedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.UpsertArticle(article); err != nil {
		t.Fatalf("upsert article: %v", err)
	}
	var id int64
	if err := s.db.QueryRow(`SELECT id FROM articles WHERE feed_id = ? AND url = ?`, feedID, articleURL).Scan(&id); err != nil {
		t.Fatalf("query article id: %v", err)
	}
	return id
}
