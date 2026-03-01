/*
Package rss provides feed discovery and article fetching.

Hides the complexity of HTTP fetching, feed format parsing (RSS 2.0, Atom,
JSON Feed), and HTML link-tag discovery behind two simple functions:
DiscoverFeeds and FetchArticles.
*/
package rss

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
)

// FeedItem is the parsed representation of a single article from a feed.
type FeedItem struct {
	URL         string
	Title       string
	Content     string
	Author      string
	ImageURL    string
	PublishedAt time.Time
}

var httpClient = &http.Client{Timeout: 15 * time.Second}

// FetchArticles parses the given RSS/Atom feed URL and returns articles.
func FetchArticles(feedURL string) ([]FeedItem, error) {
	parser := gofeed.NewParser()
	parser.Client = httpClient

	feed, err := parser.ParseURL(feedURL)
	if err != nil {
		return nil, fmt.Errorf("parse feed %s: %w", feedURL, err)
	}

	items := make([]FeedItem, 0, len(feed.Items))
	for _, item := range feed.Items {
		fi := FeedItem{
			URL:   item.Link,
			Title: item.Title,
		}

		if item.Description != "" {
			fi.Content = item.Description
		} else if item.Content != "" {
			fi.Content = item.Content
		}

		if item.Author != nil {
			fi.Author = item.Author.Name
		}

		if item.Image != nil {
			fi.ImageURL = item.Image.URL
		}

		if item.PublishedParsed != nil {
			fi.PublishedAt = *item.PublishedParsed
		} else if item.UpdatedParsed != nil {
			fi.PublishedAt = *item.UpdatedParsed
		} else {
			fi.PublishedAt = time.Now().UTC()
		}

		items = append(items, fi)
	}
	return items, nil
}

// FetchFeedTitle returns the title of a feed at the given URL.
func FetchFeedTitle(feedURL string) (string, error) {
	parser := gofeed.NewParser()
	parser.Client = httpClient

	feed, err := parser.ParseURL(feedURL)
	if err != nil {
		return "", fmt.Errorf("parse feed %s: %w", feedURL, err)
	}
	return feed.Title, nil
}

// DiscoverFeeds fetches a webpage and extracts RSS/Atom feed URLs from
// <link rel="alternate" type="application/rss+xml"> (or atom+xml) tags.
func DiscoverFeeds(pageURL string) ([]string, error) {
	resp, err := httpClient.Get(pageURL)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", pageURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: status %d", pageURL, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	return extractFeedLinks(string(body), pageURL), nil
}

// extractFeedLinks does a simple string-based search for link tags.
// Avoids pulling in an HTML parser dependency for this narrow task.
func extractFeedLinks(html, baseURL string) []string {
	var feeds []string
	lower := strings.ToLower(html)
	idx := 0

	for {
		linkStart := strings.Index(lower[idx:], "<link")
		if linkStart == -1 {
			break
		}
		linkStart += idx
		linkEnd := strings.Index(lower[linkStart:], ">")
		if linkEnd == -1 {
			break
		}
		linkEnd += linkStart

		tag := lower[linkStart : linkEnd+1]
		original := html[linkStart : linkEnd+1]

		isAlternate := strings.Contains(tag, `rel="alternate"`) || strings.Contains(tag, `rel='alternate'`)
		isFeed := strings.Contains(tag, "application/rss+xml") ||
			strings.Contains(tag, "application/atom+xml") ||
			strings.Contains(tag, "application/feed+json")

		if isAlternate && isFeed {
			if href := extractAttr(original, "href"); href != "" {
				if !strings.HasPrefix(href, "http") {
					href = strings.TrimRight(baseURL, "/") + "/" + strings.TrimLeft(href, "/")
				}
				feeds = append(feeds, href)
			}
		}

		idx = linkEnd + 1
	}

	return feeds
}

func extractAttr(tag, attr string) string {
	key := attr + `="`
	start := strings.Index(strings.ToLower(tag), key)
	if start == -1 {
		key = attr + `='`
		start = strings.Index(strings.ToLower(tag), key)
		if start == -1 {
			return ""
		}
	}
	start += len(key)
	quote := tag[start-1]
	end := strings.IndexByte(tag[start:], quote)
	if end == -1 {
		return ""
	}
	return tag[start : start+end]
}
