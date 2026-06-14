// Package rickmorty is the library behind the rickmorty command line:
// the HTTP client, request shaping, and the typed data models for the
// Rick and Morty API at rickandmortyapi.com.
//
// The API is completely open — no authentication or API key required.
// The Client sets a polite User-Agent, paces requests, and retries transient
// 429 and 5xx failures with exponential backoff.
package rickmorty

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"sync"
	"time"
)

const (
	// Host is the site this client talks to.
	Host = "rickandmortyapi.com"
)

// Config holds all tunable parameters for the Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://rickandmortyapi.com/api",
		UserAgent: "Mozilla/5.0 (compatible; rickmorty-cli/dev; +https://github.com/tamnd/rickmorty-cli)",
		Rate:      200 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
	}
}

// Client talks to the Rick and Morty API over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// Characters fetches page 1 of the character list with optional name and status
// filters. Pass limit <= 0 for all results from page 1 (up to 20).
func (c *Client) Characters(ctx context.Context, name string, status string, limit int) ([]Character, error) {
	u := c.cfg.BaseURL + "/character?page=1"
	if name != "" {
		u += "&name=" + neturl.QueryEscape(name)
	}
	if status != "" {
		u += "&status=" + neturl.QueryEscape(status)
	}
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var page charPage
	if err := json.Unmarshal(body, &page); err != nil {
		return nil, fmt.Errorf("decode characters: %w", err)
	}
	items := make([]Character, 0, len(page.Results))
	for i, r := range page.Results {
		items = append(items, Character{
			Rank:     i + 1,
			ID:       r.ID,
			Name:     r.Name,
			Status:   r.Status,
			Species:  r.Species,
			Gender:   r.Gender,
			Origin:   r.Origin.Name,
			Location: r.Location.Name,
			Episodes: len(r.Episode),
			URL:      r.URL,
		})
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items, nil
}

// Episodes fetches page 1 of the episode list. Pass limit <= 0 for all results
// from page 1 (up to 20).
func (c *Client) Episodes(ctx context.Context, limit int) ([]Episode, error) {
	u := c.cfg.BaseURL + "/episode?page=1"
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var page episodePage
	if err := json.Unmarshal(body, &page); err != nil {
		return nil, fmt.Errorf("decode episodes: %w", err)
	}
	items := make([]Episode, 0, len(page.Results))
	for i, r := range page.Results {
		items = append(items, Episode{
			Rank:       i + 1,
			ID:         r.ID,
			Name:       r.Name,
			AirDate:    r.AirDate,
			Episode:    r.Episode,
			Characters: len(r.Characters),
			URL:        r.URL,
		})
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items, nil
}

// Locations fetches page 1 of the location list. Pass limit <= 0 for all results
// from page 1 (up to 20).
func (c *Client) Locations(ctx context.Context, limit int) ([]Location, error) {
	u := c.cfg.BaseURL + "/location?page=1"
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var page locationPage
	if err := json.Unmarshal(body, &page); err != nil {
		return nil, fmt.Errorf("decode locations: %w", err)
	}
	items := make([]Location, 0, len(page.Results))
	for i, r := range page.Results {
		items = append(items, Location{
			Rank:      i + 1,
			ID:        r.ID,
			Name:      r.Name,
			Type:      r.Type,
			Dimension: r.Dimension,
			Residents: len(r.Residents),
			URL:       r.URL,
		})
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items, nil
}

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	return b, err != nil, err
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	return min(time.Duration(attempt)*500*time.Millisecond, 5*time.Second)
}
