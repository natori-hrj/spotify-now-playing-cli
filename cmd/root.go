package cmd

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "spotify-now",
	Short: "Spotify Now Playing CLI - 現在再生中の曲を表示",
	Long:  "Spotifyで現在再生中の曲のタイトル・アーティスト・アルバムをターミナルに表示するCLIツール",
	RunE:  runNow,
}

func init() {
	rootCmd.Flags().BoolP("watch", "w", false, "ウォッチモード（リアルタイム更新）")
	rootCmd.Flags().BoolP("history", "H", false, "再生履歴を表示")
	rootCmd.Flags().IntP("limit", "l", 20, "履歴の表示件数")
}

// Execute runs the root command.
func Execute() {
	_ = godotenv.Load()

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
