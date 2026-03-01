package models

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestFeedJSONOmitsFolderIDWhenNil(t *testing.T) {
	feed := Feed{
		ID:         1,
		URL:        "https://example.com/rss.xml",
		Title:      "Example",
		SourceType: "website",
		UserID:     1,
		CreatedAt:  time.Unix(1700000000, 0).UTC(),
	}

	b, err := json.Marshal(feed)
	if err != nil {
		t.Fatalf("marshal feed: %v", err)
	}
	if strings.Contains(string(b), "folder_id") {
		t.Fatalf("expected folder_id to be omitted for nil pointer, got %s", string(b))
	}
}

func TestFeedJSONIncludesFolderIDWhenPresent(t *testing.T) {
	folderID := int64(42)
	feed := Feed{
		ID:         1,
		URL:        "https://example.com/rss.xml",
		Title:      "Example",
		SourceType: "website",
		FolderID:   &folderID,
		UserID:     1,
		CreatedAt:  time.Unix(1700000000, 0).UTC(),
	}

	b, err := json.Marshal(feed)
	if err != nil {
		t.Fatalf("marshal feed: %v", err)
	}
	if !strings.Contains(string(b), `"folder_id":42`) {
		t.Fatalf("expected folder_id to be serialized, got %s", string(b))
	}
}

func TestFeedTreeNodeOmitsChildrenWhenEmpty(t *testing.T) {
	node := FeedTreeNode{
		ID:   1,
		Name: "root",
		Kind: "folder",
	}

	b, err := json.Marshal(node)
	if err != nil {
		t.Fatalf("marshal node: %v", err)
	}
	if strings.Contains(string(b), "children") {
		t.Fatalf("expected children to be omitted when empty, got %s", string(b))
	}
}
