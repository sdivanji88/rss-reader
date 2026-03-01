package ai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGenerateAIFeedSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/ai/feed" {
			t.Fatalf("expected /ai/feed, got %s", r.URL.Path)
		}

		var payload map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if payload["query"] != "golang testing" {
			t.Fatalf("expected query to be sent, got %q", payload["query"])
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"summary":"done","query":"golang testing","sources":[{"title":"Source 1","url":"https://example.com","content":"snippet","score":0.9}]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL)
	result, err := client.GenerateAIFeed("golang testing")
	if err != nil {
		t.Fatalf("GenerateAIFeed returned error: %v", err)
	}
	if result.Summary != "done" {
		t.Fatalf("expected summary 'done', got %q", result.Summary)
	}
	if len(result.Sources) != 1 {
		t.Fatalf("expected one source, got %d", len(result.Sources))
	}
}

func TestGenerateAIFeedNonOKStatusReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("upstream unavailable"))
	}))
	defer server.Close()

	client := NewClient(server.URL)
	_, err := client.GenerateAIFeed("golang")
	if err == nil {
		t.Fatal("expected error for non-200 status")
	}
	if !strings.Contains(err.Error(), "AI service returned 502") {
		t.Fatalf("expected status in error, got %v", err)
	}
}

func TestGenerateAIFeedInvalidJSONReturnsDecodeError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{not-json"))
	}))
	defer server.Close()

	client := NewClient(server.URL)
	_, err := client.GenerateAIFeed("golang")
	if err == nil {
		t.Fatal("expected decode error")
	}
	if !strings.Contains(err.Error(), "decode AI response") {
		t.Fatalf("expected decode error, got %v", err)
	}
}

func TestSearchSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/search" {
			t.Fatalf("expected /search, got %s", r.URL.Path)
		}

		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if payload["query"] != "rust rss" {
			t.Fatalf("expected query to be sent, got %#v", payload["query"])
		}
		if payload["max_results"] != float64(5) {
			t.Fatalf("expected max_results 5, got %#v", payload["max_results"])
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"title":"Result","url":"https://example.com","content":"body","score":0.7}]`))
	}))
	defer server.Close()

	client := NewClient(server.URL)
	results, err := client.Search("rust rss", 5)
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected one search result, got %d", len(results))
	}
	if results[0].Title != "Result" {
		t.Fatalf("expected title 'Result', got %q", results[0].Title)
	}
}

func TestSearchNonOKStatusReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("down"))
	}))
	defer server.Close()

	client := NewClient(server.URL)
	_, err := client.Search("query", 3)
	if err == nil {
		t.Fatal("expected error for non-200 status")
	}
	if !strings.Contains(err.Error(), "search service returned 503") {
		t.Fatalf("expected status in error, got %v", err)
	}
}
