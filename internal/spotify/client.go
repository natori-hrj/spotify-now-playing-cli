package spotify

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const baseURL = "https://api.spotify.com/v1"

// Client wraps an authenticated HTTP client for Spotify API calls.
type Client struct {
	http *http.Client
}

// NewClient creates a new Spotify API client.
func NewClient(httpClient *http.Client) *Client {
	return &Client{http: httpClient}
}

// Artist represents a Spotify artist.
type Artist struct {
	Name string `json:"name"`
}

// Image represents a Spotify image.
type Image struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// Album represents a Spotify album.
type Album struct {
	Name   string  `json:"name"`
	Images []Image `json:"images"`
}

// Track represents a Spotify track.
type Track struct {
	Name       string   `json:"name"`
	Artists    []Artist `json:"artists"`
	Album      Album    `json:"album"`
	DurationMs int      `json:"duration_ms"`
}

// NowPlaying represents the currently playing state.
type NowPlaying struct {
	IsPlaying  bool  `json:"is_playing"`
	ProgressMs int   `json:"progress_ms"`
	Item       Track `json:"item"`
}

// HistoryItem represents a recently played track.
type HistoryItem struct {
	Track    Track  `json:"track"`
	PlayedAt string `json:"played_at"`
}

// RecentlyPlayed represents the response from recently-played endpoint.
type RecentlyPlayed struct {
	Items []HistoryItem `json:"items"`
}

// GetNowPlaying fetches the currently playing track.
func (c *Client) GetNowPlaying() (*NowPlaying, error) {
	resp, err := c.http.Get(baseURL + "/me/player/currently-playing")
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil, nil // Nothing is playing
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var np NowPlaying
	if err := json.NewDecoder(resp.Body).Decode(&np); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &np, nil
}

// GetRecentlyPlayed fetches recently played tracks.
func (c *Client) GetRecentlyPlayed(limit int) (*RecentlyPlayed, error) {
	url := fmt.Sprintf("%s/me/player/recently-played?limit=%d", baseURL, limit)
	resp, err := c.http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var rp RecentlyPlayed
	if err := json.NewDecoder(resp.Body).Decode(&rp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &rp, nil
}

// ArtistNames returns a comma-separated list of artist names.
func (t *Track) ArtistNames() string {
	if len(t.Artists) == 0 {
		return "Unknown"
	}
	names := t.Artists[0].Name
	for _, a := range t.Artists[1:] {
		names += ", " + a.Name
	}
	return names
}

// ParsePlayedAt parses the played_at timestamp.
func (h *HistoryItem) ParsePlayedAt() (time.Time, error) {
	return time.Parse(time.RFC3339, h.PlayedAt)
}
