package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"time"

	"github.com/natori-hrj/spotify-now-playing-cli/internal/auth"
	"github.com/natori-hrj/spotify-now-playing-cli/internal/display"
	"github.com/natori-hrj/spotify-now-playing-cli/internal/spotify"
	"github.com/spf13/cobra"
)

const playerInterval = 5 * time.Second

func init() {
	rootCmd.AddCommand(playerCmd)
	rootCmd.AddCommand(playerViewCmd)
}

// playerCmd opens a WezTerm split pane at the top and runs the player view in it.
var playerCmd = &cobra.Command{
	Use:   "player",
	Short: "WezTermの上部ペインにプレイヤーを表示",
	Long:  "WezTermのペイン分割を使い、上部に常駐するミニプレイヤーを起動します",
	RunE:  runPlayer,
}

// playerViewCmd is the internal command that runs inside the split pane.
var playerViewCmd = &cobra.Command{
	Use:    "player-view",
	Short:  "プレイヤービュー（内部用）",
	Hidden: true,
	RunE:   runPlayerView,
}

func runPlayer(cmd *cobra.Command, args []string) error {
	// Check if wezterm CLI is available
	if _, err := exec.LookPath("wezterm"); err != nil {
		return fmt.Errorf("wezterm CLIが見つかりません。WezTermを使用してください")
	}

	// Get the path to our own binary
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}

	// Split a pane at the top with ~8 rows for the player
	splitCmd := exec.Command("wezterm", "cli", "split-pane",
		"--top",
		"--cells", "8",
		"--",
		self, "player-view",
	)
	splitCmd.Env = os.Environ()

	output, err := splitCmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("WezTermペイン分割に失敗: %w\n%s", err, string(output))
	}

	fmt.Println("プレイヤーを上部ペインに起動しました")
	fmt.Println("ペインを閉じるには上部ペインで Ctrl+C を押してください")
	return nil
}

func runPlayerView(cmd *cobra.Command, args []string) error {
	client, err := auth.GetClient()
	if err != nil {
		return err
	}
	sc := spotify.NewClient(client)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)

	ticker := time.NewTicker(playerInterval)
	defer ticker.Stop()

	// Initial render
	renderPlayerOnce(sc)

	for {
		select {
		case <-ticker.C:
			renderPlayerOnce(sc)
		case <-sigCh:
			display.ClearScreen()
			return nil
		}
	}
}

func renderPlayerOnce(sc *spotify.Client) {
	np, err := sc.GetNowPlaying()
	if err != nil {
		display.ClearScreen()
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	display.ClearScreen()

	// Render album art
	artURL := display.AlbumArtURL(np)
	if artURL != "" {
		if err := display.RenderAlbumArt(artURL); err != nil {
			// Silently skip image if rendering fails
		}
	}

	// Render text info
	fmt.Print(display.RenderPlayer(np))
}
