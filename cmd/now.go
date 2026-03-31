package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/natori-hrj/spotify-now-playing-cli/internal/auth"
	"github.com/natori-hrj/spotify-now-playing-cli/internal/display"
	"github.com/natori-hrj/spotify-now-playing-cli/internal/spotify"
	"github.com/spf13/cobra"
)

const watchInterval = 5 * time.Second

func runNow(cmd *cobra.Command, args []string) error {
	history, _ := cmd.Flags().GetBool("history")
	if history {
		return runHistory(cmd)
	}

	watch, _ := cmd.Flags().GetBool("watch")

	client, err := auth.GetClient()
	if err != nil {
		return err
	}
	sc := spotify.NewClient(client)

	if !watch {
		return showNowPlaying(sc)
	}

	return watchNowPlaying(sc)
}

func showNowPlaying(sc *spotify.Client) error {
	np, err := sc.GetNowPlaying()
	if err != nil {
		return err
	}
	fmt.Print(display.FormatNowPlaying(np))
	return nil
}

func watchNowPlaying(sc *spotify.Client) error {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)

	fmt.Println("ウォッチモード (Ctrl+C で終了)")
	fmt.Println()

	ticker := time.NewTicker(watchInterval)
	defer ticker.Stop()

	// Show immediately on start
	if err := showNowPlayingClear(sc); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	}

	for {
		select {
		case <-ticker.C:
			if err := showNowPlayingClear(sc); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			}
		case <-sigCh:
			fmt.Println("\n終了します")
			return nil
		}
	}
}

func showNowPlayingClear(sc *spotify.Client) error {
	np, err := sc.GetNowPlaying()
	if err != nil {
		return err
	}
	// Move cursor up and clear previous output (6 lines max)
	fmt.Print("\033[6A\033[J")
	fmt.Print(display.FormatNowPlaying(np))
	return nil
}

func runHistory(cmd *cobra.Command) error {
	limit, _ := cmd.Flags().GetInt("limit")

	client, err := auth.GetClient()
	if err != nil {
		return err
	}
	sc := spotify.NewClient(client)

	rp, err := sc.GetRecentlyPlayed(limit)
	if err != nil {
		return err
	}
	fmt.Print(display.FormatHistory(rp))
	return nil
}
