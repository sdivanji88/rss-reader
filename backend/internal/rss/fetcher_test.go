package rss

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchArticlesParsesRSSFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<?xml version="1.0"?>
<rss version="2.0">
  <channel>
    <title>Example Feed</title>
    <item>
      <title>Article One</title>
      <link>https://example.com/a1</link>
      <description>Short summary</description>
      <pubDate>Mon, 02 Jan 2006 15:04:05 MST</pubDate>
      <author>author@example.com (Alice)</author>
    </item>
  </channel>
</rss>`))
	}))
	defer server.Close()

	items, err := FetchArticles(server.URL)
	if err != nil {
		t.Fatalf("FetchArticles returned error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected one item, got %d", len(items))
	}
	if items[0].URL != "https://example.com/a1" {
		t.Fatalf("unexpected item URL: %q", items[0].URL)
	}
	if items[0].Content != "Short summary" {
		t.Fatalf("unexpected item content: %q", items[0].Content)
	}
	if items[0].PublishedAt.IsZero() {
		t.Fatal("expected PublishedAt to be parsed")
	}
}

func TestFetchArticlesReturnsErrorForInvalidFeed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("not a feed"))
	}))
	defer server.Close()

	_, err := FetchArticles(server.URL)
	if err == nil {
		t.Fatal("expected parse error for invalid feed response")
	}
}

func TestFetchFeedTitleReturnsTitle(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<?xml version="1.0"?>
<rss version="2.0">
  <channel>
    <title>My Feed Title</title>
    <item>
      <title>One</title>
      <link>https://example.com/a1</link>
    </item>
  </channel>
</rss>`))
	}))
	defer server.Close()

	title, err := FetchFeedTitle(server.URL)
	if err != nil {
		t.Fatalf("FetchFeedTitle returned error: %v", err)
	}
	if title != "My Feed Title" {
		t.Fatalf("expected feed title, got %q", title)
	}
}

func TestDiscoverFeedsExtractsAbsoluteAndRelativeLinks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`
<html>
  <head>
    <link rel="alternate" type="application/rss+xml" href="/rss.xml">
    <link rel="alternate" type="application/atom+xml" href="https://cdn.example.com/atom.xml">
    <link rel="stylesheet" href="/styles.css">
  </head>
</html>`))
	}))
	defer server.Close()

	feeds, err := DiscoverFeeds(server.URL + "/blog")
	if err != nil {
		t.Fatalf("DiscoverFeeds returned error: %v", err)
	}
	if len(feeds) != 2 {
		t.Fatalf("expected two discovered feeds, got %d (%v)", len(feeds), feeds)
	}
	if !strings.HasPrefix(feeds[0], server.URL) {
		t.Fatalf("expected relative URL to be resolved against base URL, got %q", feeds[0])
	}
	if feeds[1] != "https://cdn.example.com/atom.xml" {
		t.Fatalf("unexpected absolute feed URL: %q", feeds[1])
	}
}

func TestDiscoverFeedsReturnsErrorForNonOKStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	_, err := DiscoverFeeds(server.URL)
	if err == nil {
		t.Fatal("expected status error for non-200 response")
	}
}

func TestExtractFeedLinksAndAttrHelpers(t *testing.T) {
	html := `<link rel='alternate' type='application/feed+json' href='/feed.json'>`
	feeds := extractFeedLinks(html, "https://example.com/news")
	if len(feeds) != 1 || feeds[0] != "https://example.com/news/feed.json" {
		t.Fatalf("unexpected extracted feeds: %v", feeds)
	}

	if got := extractAttr(`<link href="https://example.com/rss.xml">`, "href"); got != "https://example.com/rss.xml" {
		t.Fatalf("expected quoted attr value, got %q", got)
	}
	if got := extractAttr(`<link rel='alternate'>`, "href"); got != "" {
		t.Fatalf("expected missing attribute to return empty string, got %q", got)
	}
}
