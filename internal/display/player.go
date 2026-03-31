package display

import (
	"fmt"
	"os"
	"strings"

	"github.com/natori-hrj/spotify-now-playing-cli/internal/spotify"
)

const playerBarWidth = 25

// ClearScreen clears the terminal screen and moves cursor to top.
func ClearScreen() {
	fmt.Fprint(os.Stdout, "\033[2J\033[H")
}

// RenderPlayer renders a compact player view for the WezTerm pane.
func RenderPlayer(np *spotify.NowPlaying) string {
	if np == nil {
		return renderBox("再生中の曲はありません", "", "", "", 0, 0, false)
	}

	return renderBox(
		np.Item.Name,
		np.Item.ArtistNames(),
		np.Item.Album.Name,
		playerProgressBar(np.ProgressMs, np.Item.DurationMs),
		np.ProgressMs,
		np.Item.DurationMs,
		np.IsPlaying,
	)
}

// AlbumArtURL returns the smallest album art URL suitable for terminal display.
func AlbumArtURL(np *spotify.NowPlaying) string {
	if np == nil || len(np.Item.Album.Images) == 0 {
		return ""
	}
	// Pick the smallest image (last in array, Spotify sorts large→small)
	images := np.Item.Album.Images
	return images[len(images)-1].URL
}

func renderBox(title, artist, album, bar string, progressMs, durationMs int, isPlaying bool) string {
	status := "▶"
	if !isPlaying && title != "" {
		status = "⏸"
	}

	var b strings.Builder

	if title == "" {
		// No track playing
		fmt.Fprintf(&b, "  %s\n", title)
		return b.String()
	}

	progress := formatDuration(progressMs)
	duration := formatDuration(durationMs)

	fmt.Fprintf(&b, "  %s %s\n", status, truncate(title, 40))
	fmt.Fprintf(&b, "    %s\n", truncate(artist, 38))
	fmt.Fprintf(&b, "    %s\n", truncate(album, 38))
	fmt.Fprintf(&b, "    %s %s %s\n", progress, bar, duration)

	return b.String()
}

func playerProgressBar(progressMs, durationMs int) string {
	if durationMs == 0 {
		return "░░░░░░░░░░░░░░░░░░░░░░░░░"
	}

	ratio := float64(progressMs) / float64(durationMs)
	filled := int(ratio * float64(playerBarWidth))
	if filled > playerBarWidth {
		filled = playerBarWidth
	}

	return strings.Repeat("█", filled) + strings.Repeat("░", playerBarWidth-filled)
}

func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-1]) + "…"
}
