package display

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"

	"github.com/BourgeoisBear/rasterm"
)

// RenderAlbumArt fetches an album art URL and renders it inline in the terminal
// using iTerm2 inline image protocol (supported by WezTerm).
func RenderAlbumArt(url string) error {
	if url == "" {
		return nil
	}

	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to fetch album art: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("album art fetch returned status %d", resp.StatusCode)
	}

	// Limit read to 5MB
	limited := io.LimitReader(resp.Body, 5*1024*1024)
	img, _, err := image.Decode(limited)
	if err != nil {
		return fmt.Errorf("failed to decode album art: %w", err)
	}

	return rasterm.ItermWriteImage(os.Stdout, img)
}
