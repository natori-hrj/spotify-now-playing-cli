package display

import (
	"strings"
	"testing"

	"github.com/natori-hrj/spotify-now-playing-cli/internal/spotify"
)

func TestRenderPlayer(t *testing.T) {
	t.Run("nil returns no-playing message", func(t *testing.T) {
		got := RenderPlayer(nil)
		if !strings.Contains(got, "再生中の曲はありません") {
			t.Errorf("expected no-playing message, got %q", got)
		}
	})

	t.Run("playing track", func(t *testing.T) {
		np := &spotify.NowPlaying{
			IsPlaying:  true,
			ProgressMs: 120000,
			Item: spotify.Track{
				Name:       "Test Song",
				Artists:    []spotify.Artist{{Name: "Test Artist"}},
				Album:      spotify.Album{Name: "Test Album"},
				DurationMs: 240000,
			},
		}
		got := RenderPlayer(np)
		if !strings.Contains(got, "▶") {
			t.Error("expected play icon")
		}
		if !strings.Contains(got, "Test Song") {
			t.Error("expected track name")
		}
		if !strings.Contains(got, "Test Artist") {
			t.Error("expected artist name")
		}
		if !strings.Contains(got, "█") {
			t.Error("expected filled progress bar")
		}
	})

	t.Run("paused track", func(t *testing.T) {
		np := &spotify.NowPlaying{
			IsPlaying:  false,
			ProgressMs: 0,
			Item: spotify.Track{
				Name:       "Song",
				Artists:    []spotify.Artist{{Name: "A"}},
				Album:      spotify.Album{Name: "B"},
				DurationMs: 180000,
			},
		}
		got := RenderPlayer(np)
		if !strings.Contains(got, "⏸") {
			t.Error("expected pause icon")
		}
	})
}

func TestAlbumArtURL(t *testing.T) {
	t.Run("nil returns empty", func(t *testing.T) {
		if got := AlbumArtURL(nil); got != "" {
			t.Errorf("expected empty, got %q", got)
		}
	})

	t.Run("no images returns empty", func(t *testing.T) {
		np := &spotify.NowPlaying{
			Item: spotify.Track{
				Album: spotify.Album{Images: nil},
			},
		}
		if got := AlbumArtURL(np); got != "" {
			t.Errorf("expected empty, got %q", got)
		}
	})

	t.Run("returns smallest image", func(t *testing.T) {
		np := &spotify.NowPlaying{
			Item: spotify.Track{
				Album: spotify.Album{
					Images: []spotify.Image{
						{URL: "https://large.jpg", Width: 640, Height: 640},
						{URL: "https://medium.jpg", Width: 300, Height: 300},
						{URL: "https://small.jpg", Width: 64, Height: 64},
					},
				},
			},
		}
		got := AlbumArtURL(np)
		if got != "https://small.jpg" {
			t.Errorf("expected smallest image URL, got %q", got)
		}
	})
}

func TestPlayerProgressBar(t *testing.T) {
	tests := []struct {
		name     string
		progress int
		duration int
		wantFill int
	}{
		{"zero duration", 0, 0, 0},
		{"half", 100, 200, 12},
		{"full", 200, 200, 25},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bar := playerProgressBar(tt.progress, tt.duration)
			filled := strings.Count(bar, "█")
			if filled != tt.wantFill {
				t.Errorf("playerProgressBar(%d, %d) filled=%d, want %d",
					tt.progress, tt.duration, filled, tt.wantFill)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input string
		max   int
		want  string
	}{
		{"short", 10, "short"},
		{"exactly10!", 10, "exactly10!"},
		{"this is too long", 10, "this is t…"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := truncate(tt.input, tt.max); got != tt.want {
				t.Errorf("truncate(%q, %d) = %q, want %q", tt.input, tt.max, got, tt.want)
			}
		})
	}
}
