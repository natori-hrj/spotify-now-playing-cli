package cmd

import (
	"github.com/natori-hrj/spotify-now-playing-cli/internal/auth"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(loginCmd)
}

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Spotifyアカウントで認証",
	Long:  "OAuth2.0 Authorization Code Flowを使用してSpotifyアカウントで認証します",
	RunE: func(cmd *cobra.Command, args []string) error {
		return auth.Login()
	},
}
