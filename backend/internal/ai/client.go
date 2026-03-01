/*
Package ai provides an HTTP client for the Python AI service.

Hides the protocol details of communicating with the LangGraph-based
AI service (running on port 2024). Callers simply pass a query string
and receive a result.
*/
package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client communicates with the Python AI service.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 120 * time.Second},
	}
}

// SearchResult represents a single web search result from the AI service.
type SearchResult struct {
	Title   string  `json:"title"`
	URL     string  `json:"url"`
	Content string  `json:"content"`
	Score   float64 `json:"score"`
}

// AIFeedResult is the response from the AI feed endpoint.
type AIFeedResult struct {
	Summary string         `json:"summary"`
	Sources []SearchResult `json:"sources"`
	Query   string         `json:"query"`
}

// GenerateAIFeed sends a topic query to the AI service and returns
// a synthesized summary with sources.
func (c *Client) GenerateAIFeed(query string) (*AIFeedResult, error) {
	payload := map[string]string{"query": query}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	resp, err := c.httpClient.Post(
		c.baseURL+"/ai/feed",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("call AI service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("AI service returned %d: %s", resp.StatusCode, string(errBody))
	}

	var result AIFeedResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode AI response: %w", err)
	}
	return &result, nil
}

// Search sends a raw search query and returns results without AI summarization.
func (c *Client) Search(query string, maxResults int) ([]SearchResult, error) {
	payload := map[string]any{"query": query, "max_results": maxResults}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	resp, err := c.httpClient.Post(
		c.baseURL+"/search",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("call search service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("search service returned %d: %s", resp.StatusCode, string(errBody))
	}

	var results []SearchResult
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, fmt.Errorf("decode search response: %w", err)
	}
	return results, nil
}
