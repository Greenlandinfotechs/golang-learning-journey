package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// NEWS API CLIENT
// Wraps the NewsAPI.org REST API. All communication goes through this struct.
// Keeping it behind an interface makes it mockable in tests.
// ─────────────────────────────────────────────────────────────────────────────

// newsAPISource is the "source" object inside a NewsAPI article.
type newsAPISource struct {
	Name string `json:"name"`
}

// newsAPIArticle is one article returned by NewsAPI.
type newsAPIArticle struct {
	Source      newsAPISource `json:"source"`
	Author      string        `json:"author"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	URL         string        `json:"url"`
	URLToImage  string        `json:"urlToImage"`
	PublishedAt string        `json:"publishedAt"` // "2024-01-15T10:30:00Z"
	Content     string        `json:"content"`
}

// newsAPIResponse is the top-level response from /v2/everything.
type newsAPIResponse struct {
	Status       string           `json:"status"`
	TotalResults int              `json:"totalResults"`
	Articles     []newsAPIArticle `json:"articles"`
	Code         string           `json:"code"`    // present on errors
	Message      string           `json:"message"` // present on errors
}

// NewsClient fetches articles from newsapi.org.
type NewsClient struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

// NewNewsClient creates a NewsClient with a 10-second HTTP timeout.
func NewNewsClient(apiKey, baseURL string) *NewsClient {
	return &NewsClient{
		apiKey:  apiKey,
		baseURL: baseURL,
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// FetchArticles calls the /v2/everything endpoint with the given filter
// and returns a slice of Article ready to be stored in MySQL.
func (c *NewsClient) FetchArticles(ctx context.Context, f NewsFilter) ([]Article, error) {
	// Build query parameters
	params := url.Values{}
	params.Set("apiKey", c.apiKey)
	params.Set("pageSize", strconv.Itoa(clamp(f.PageSize, 1, 100)))
	params.Set("page", strconv.Itoa(max1(f.Page)))

	if f.Keyword != "" {
		params.Set("q", f.Keyword)
	} else {
		// NewsAPI requires at least one search parameter — default to top news
		params.Set("q", "technology")
	}
	if f.Language != "" {
		params.Set("language", f.Language)
	}
	if !f.From.IsZero() {
		params.Set("from", f.From.Format(time.RFC3339))
	}
	if !f.To.IsZero() {
		params.Set("to", f.To.Format(time.RFC3339))
	}
	params.Set("sortBy", "publishedAt")

	endpoint := c.baseURL + "/everything?" + params.Encode()

	// Build and fire the request
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("building news request: %w", err)
	}
	req.Header.Set("User-Agent", "NewsBackend/1.0")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling newsapi: %w", err)
	}
	defer resp.Body.Close()

	// Decode the response
	var apiResp newsAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("decoding newsapi response: %w", err)
	}

	// Check for API-level errors
	if apiResp.Status != "ok" {
		return nil, fmt.Errorf("newsapi error %s: %s", apiResp.Code, apiResp.Message)
	}

	// Convert NewsAPI format to our internal Article type
	articles := make([]Article, 0, len(apiResp.Articles))
	for _, a := range apiResp.Articles {
		// Skip articles with empty titles or removed content
		if a.Title == "" || strings.Contains(a.Title, "[Removed]") {
			continue
		}

		publishedAt, err := time.Parse(time.RFC3339, a.PublishedAt)
		if err != nil {
			publishedAt = time.Now() // fallback if date is malformed
		}

		articles = append(articles, Article{
			SourceName:  a.Source.Name,
			Author:      a.Author,
			Title:       a.Title,
			Description: a.Description,
			URL:         a.URL,
			ImageURL:    a.URLToImage,
			PublishedAt: publishedAt,
			Content:     a.Content,
			Language:    f.Language,
			Keywords:    f.Keyword,
		})
	}
	return articles, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// HELPERS
// ─────────────────────────────────────────────────────────────────────────────

func clamp(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func max1(v int) int {
	if v < 1 {
		return 1
	}
	return v
}
