package spotify

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTrack_ArtistNames(t *testing.T) {
	tests := []struct {
		name    string
		artists []Artist
		want    string
	}{
		{"no artists", nil, "Unknown"},
		{"single artist", []Artist{{Name: "Artist1"}}, "Artist1"},
		{"multiple artists", []Artist{{Name: "A"}, {Name: "B"}, {Name: "C"}}, "A, B, C"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := &Track{Artists: tt.artists}
			if got := tr.ArtistNames(); got != tt.want {
				t.Errorf("ArtistNames() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHistoryItem_ParsePlayedAt(t *testing.T) {
	item := HistoryItem{PlayedAt: "2024-01-15T10:30:00Z"}
	got, err := item.ParsePlayedAt()
	if err != nil {
		t.Fatalf("ParsePlayedAt() error: %v", err)
	}
	if got.Hour() != 10 || got.Minute() != 30 {
		t.Errorf("ParsePlayedAt() = %v, want 10:30", got)
	}
}

func TestClient_GetNowPlaying(t *testing.T) {
	t.Run("playing", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{
				"is_playing": true,
				"progress_ms": 60000,
				"item": {
					"name": "TestSong",
					"artists": [{"name": "TestArtist"}],
					"album": {"name": "TestAlbum"},
					"duration_ms": 200000
				}
			}`))
		}))
		defer server.Close()

		client := &Client{http: server.Client()}
		// Override base URL by using a custom transport
		origURL := baseURL
		client.http = &http.Client{
			Transport: &rewriteTransport{base: server.URL},
		}

		np, err := client.GetNowPlaying()
		if err != nil {
			t.Fatalf("GetNowPlaying() error: %v", err)
		}
		_ = origURL
		if np == nil {
			t.Fatal("expected non-nil NowPlaying")
		}
		if np.Item.Name != "TestSong" {
			t.Errorf("track name = %q, want TestSong", np.Item.Name)
		}
		if !np.IsPlaying {
			t.Error("expected IsPlaying to be true")
		}
	})

	t.Run("no content", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}))
		defer server.Close()

		client := &Client{
			http: &http.Client{
				Transport: &rewriteTransport{base: server.URL},
			},
		}

		np, err := client.GetNowPlaying()
		if err != nil {
			t.Fatalf("GetNowPlaying() error: %v", err)
		}
		if np != nil {
			t.Error("expected nil NowPlaying for no content")
		}
	})
}

func TestClient_GetRecentlyPlayed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"items": [
				{
					"track": {
						"name": "Song1",
						"artists": [{"name": "Artist1"}],
						"album": {"name": "Album1"},
						"duration_ms": 180000
					},
					"played_at": "2024-01-15T10:00:00Z"
				}
			]
		}`))
	}))
	defer server.Close()

	client := &Client{
		http: &http.Client{
			Transport: &rewriteTransport{base: server.URL},
		},
	}

	rp, err := client.GetRecentlyPlayed(5)
	if err != nil {
		t.Fatalf("GetRecentlyPlayed() error: %v", err)
	}
	if len(rp.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(rp.Items))
	}
	if rp.Items[0].Track.Name != "Song1" {
		t.Errorf("track name = %q, want Song1", rp.Items[0].Track.Name)
	}
}

// rewriteTransport rewrites requests to point to the test server.
type rewriteTransport struct {
	base string
}

func (t *rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.URL.Scheme = "http"
	req.URL.Host = t.base[len("http://"):]
	return http.DefaultTransport.RoundTrip(req)
}
