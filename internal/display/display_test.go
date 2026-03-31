package display

import (
	"strings"
	"testing"

	"github.com/natori-hrj/spotify-now-playing-cli/internal/spotify"
)

func TestFormatNowPlaying(t *testing.T) {
	t.Run("nil returns message", func(t *testing.T) {
		got := FormatNowPlaying(nil)
		if !strings.Contains(got, "再生中の曲はありません") {
			t.Errorf("expected no-playing message, got %q", got)
		}
	})

	t.Run("playing track", func(t *testing.T) {
		np := &spotify.NowPlaying{
			IsPlaying:  true,
			ProgressMs: 60000,
			Item: spotify.Track{
				Name:       "TestSong",
				Artists:    []spotify.Artist{{Name: "TestArtist"}},
				Album:      spotify.Album{Name: "TestAlbum"},
				DurationMs: 200000,
			},
		}
		got := FormatNowPlaying(np)
		if !strings.Contains(got, "再生中") {
			t.Error("expected playing status")
		}
		if !strings.Contains(got, "TestSong") {
			t.Error("expected track name")
		}
		if !strings.Contains(got, "TestArtist") {
			t.Error("expected artist name")
		}
		if !strings.Contains(got, "TestAlbum") {
			t.Error("expected album name")
		}
		if !strings.Contains(got, "1:00") {
			t.Error("expected progress time")
		}
		if !strings.Contains(got, "3:20") {
			t.Error("expected duration time")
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
		got := FormatNowPlaying(np)
		if !strings.Contains(got, "一時停止") {
			t.Error("expected paused status")
		}
	})
}

func TestFormatHistory(t *testing.T) {
	t.Run("nil returns message", func(t *testing.T) {
		got := FormatHistory(nil)
		if !strings.Contains(got, "再生履歴はありません") {
			t.Errorf("expected no-history message, got %q", got)
		}
	})

	t.Run("with items", func(t *testing.T) {
		rp := &spotify.RecentlyPlayed{
			Items: []spotify.HistoryItem{
				{
					Track: spotify.Track{
						Name:    "Song1",
						Artists: []spotify.Artist{{Name: "Artist1"}},
					},
					PlayedAt: "2024-01-15T10:00:00Z",
				},
			},
		}
		got := FormatHistory(rp)
		if !strings.Contains(got, "Song1") {
			t.Error("expected track name")
		}
		if !strings.Contains(got, "Artist1") {
			t.Error("expected artist name")
		}
	})
}

func TestProgressBar(t *testing.T) {
	tests := []struct {
		name     string
		progress int
		duration int
		wantFill int
	}{
		{"zero duration", 0, 0, 0},
		{"half", 100, 200, 15},
		{"full", 200, 200, 30},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bar := progressBar(tt.progress, tt.duration)
			filled := strings.Count(bar, "=")
			if filled != tt.wantFill {
				t.Errorf("progressBar(%d, %d) filled=%d, want %d, bar=%q",
					tt.progress, tt.duration, filled, tt.wantFill, bar)
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		ms   int
		want string
	}{
		{0, "0:00"},
		{60000, "1:00"},
		{90000, "1:30"},
		{200000, "3:20"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := formatDuration(tt.ms); got != tt.want {
				t.Errorf("formatDuration(%d) = %q, want %q", tt.ms, got, tt.want)
			}
		})
	}
}
