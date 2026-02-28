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
