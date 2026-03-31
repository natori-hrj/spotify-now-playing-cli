package display

import (
	"fmt"
	"strings"
	"time"

	"github.com/natori-hrj/spotify-now-playing-cli/internal/spotify"
)

const progressBarWidth = 30

// FormatNowPlaying formats the currently playing track for terminal output.
func FormatNowPlaying(np *spotify.NowPlaying) string {
	if np == nil {
		return "再生中の曲はありません"
	}

	status := "▶ 再生中"
	if !np.IsPlaying {
		status = "⏸ 一時停止"
	}

	progress := formatDuration(np.ProgressMs)
	duration := formatDuration(np.Item.DurationMs)
	bar := progressBar(np.ProgressMs, np.Item.DurationMs)

	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", status)
	fmt.Fprintf(&b, "♪ %s\n", np.Item.Name)
	fmt.Fprintf(&b, "  %s\n", np.Item.ArtistNames())
	fmt.Fprintf(&b, "  %s\n", np.Item.Album.Name)
	fmt.Fprintf(&b, "  %s %s %s\n", progress, bar, duration)
	return b.String()
}

// FormatHistory formats recently played tracks for terminal output.
func FormatHistory(rp *spotify.RecentlyPlayed) string {
	if rp == nil || len(rp.Items) == 0 {
		return "再生履歴はありません"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "再生履歴:\n\n")
	for i, item := range rp.Items {
		playedAt, err := item.ParsePlayedAt()
		timeStr := item.PlayedAt
		if err == nil {
			timeStr = playedAt.Local().Format("2006-01-02 15:04")
		}
		fmt.Fprintf(&b, "%2d. [%s] %s - %s\n", i+1, timeStr, item.Track.ArtistNames(), item.Track.Name)
	}
	return b.String()
}

func progressBar(progressMs, durationMs int) string {
	if durationMs == 0 {
		return "[" + strings.Repeat("-", progressBarWidth) + "]"
	}

	ratio := float64(progressMs) / float64(durationMs)
	filled := int(ratio * float64(progressBarWidth))
	if filled > progressBarWidth {
		filled = progressBarWidth
	}

	return "[" + strings.Repeat("=", filled) + strings.Repeat("-", progressBarWidth-filled) + "]"
}

func formatDuration(ms int) string {
	d := time.Duration(ms) * time.Millisecond
	minutes := int(d.Minutes())
	seconds := int(d.Seconds()) % 60
	return fmt.Sprintf("%d:%02d", minutes, seconds)
}
