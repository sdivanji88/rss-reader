package store

import (
	"testing"
)

func TestReadRecentlyReadTrimToTen(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer s.Close()

	if err := s.Migrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	feed := &Feed{
		URL:        "https://example.com/rss",
		Title:      "Example",
		SourceType: "website",
		UserID:     1,
	}
	if err := s.CreateFeed(feed); err != nil {
		t.Fatalf("create feed: %v", err)
	}

	for i := 1; i <= 12; i++ {
		_, err := s.db.Exec(
			`INSERT INTO articles (feed_id, url, title, content, published_at) VALUES (?, ?, ?, '', datetime('now'))`,
			feed.ID,
			"https://example.com/article/"+string(rune('a'+i)),
			"Article",
		)
		if err != nil {
			t.Fatalf("insert article: %v", err)
		}

		var articleID int64
		err = s.db.QueryRow(`SELECT id FROM articles ORDER BY id DESC LIMIT 1`).Scan(&articleID)
		if err != nil {
			t.Fatalf("fetch article id: %v", err)
		}

		if err := s.RecordRead(1, articleID); err != nil {
			t.Fatalf("record recently read: %v", err)
		}
	}

	items, err := s.ListRecentlyRead(1)
	if err != nil {
		t.Fatalf("list recently read: %v", err)
	}
	if len(items) != 10 {
		t.Fatalf("expected 10 items, got %d", len(items))
	}
}

func TestFeedExistsForUser(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer s.Close()

	feed := &Feed{
		URL:        "https://example.com/rss",
		Title:      "Example",
		SourceType: "website",
		UserID:     1,
	}
	if err := s.CreateFeed(feed); err != nil {
		t.Fatalf("create feed: %v", err)
	}

	exists, err := s.FeedExistsForUser(1, "https://example.com/rss")
	if err != nil {
		t.Fatalf("FeedExistsForUser returned error: %v", err)
	}
	if !exists {
		t.Fatal("expected feed to exist")
	}

	missing, err := s.FeedExistsForUser(1, "https://example.com/missing")
	if err != nil {
		t.Fatalf("FeedExistsForUser for missing feed returned error: %v", err)
	}
	if missing {
		t.Fatal("expected missing feed to not exist")
	}
}

func TestGetOrCreateFolderReusesExistingByParent(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer s.Close()

	root, err := s.GetOrCreateFolder(1, "Tech", nil)
	if err != nil {
		t.Fatalf("create root folder: %v", err)
	}
	childOne, err := s.GetOrCreateFolder(1, "Go", &root.ID)
	if err != nil {
		t.Fatalf("create child folder: %v", err)
	}
	childTwo, err := s.GetOrCreateFolder(1, "Go", &root.ID)
	if err != nil {
		t.Fatalf("reuse child folder: %v", err)
	}

	if childOne.ID != childTwo.ID {
		t.Fatalf("expected same folder id, got %d and %d", childOne.ID, childTwo.ID)
	}

	rootTwo, err := s.GetOrCreateFolder(1, "Tech-2", nil)
	if err != nil {
		t.Fatalf("create second root folder: %v", err)
	}
	childUnderSecondRoot, err := s.GetOrCreateFolder(1, "Go", &rootTwo.ID)
	if err != nil {
		t.Fatalf("create child folder under second root: %v", err)
	}

	if childUnderSecondRoot.ID == childOne.ID {
		t.Fatal("expected same name under different parent to create a distinct folder")
	}
}
