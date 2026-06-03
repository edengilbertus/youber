package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/edengilbert/youber/internal/cli"
	"github.com/spf13/cobra"
)

var (
	outputFlag  string
	qualityFlag string
	forceFlag   bool
)

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "youber [url]",
		Short: "YOUBER is a YouTube Live Stream Downloader",
		Long:  `A command line tool to download YouTube live streams and mux them into MKV files.`,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var url string
			if len(args) > 0 {
				url = args[0]
			} else {
				fmt.Print("Enter YouTube Live Stream URL: ")
				fmt.Scanln(&url)
				if url == "" {
					return fmt.Errorf("URL cannot be empty")
				}
			}
			if outputFlag == "" {
				outputFlag = "output.mkv"
			}
			
			if qualityFlag == "" {
				fmt.Print("Enter preferred quality (e.g. 1080p, 720p) [default: highest]: ")
				fmt.Scanln(&qualityFlag)
			}
			
			if _, err := os.Stat(outputFlag); err == nil && !forceFlag {
				fmt.Printf("File '%s' already exists. Overwrite? [y/N]: ", outputFlag)
				var response string
				fmt.Scanln(&response)
				if response != "y" && response != "Y" && response != "yes" && response != "Yes" {
					return fmt.Errorf("aborted by user")
				}
			}

			coordinator := cli.NewCoordinator()
			return coordinator.Coordinate(cmd.Context(), url, outputFlag, qualityFlag)
		},
	}

	rootCmd.PersistentFlags().StringVarP(&outputFlag, "output", "o", "", "output file path")
	rootCmd.PersistentFlags().StringVarP(&qualityFlag, "quality", "q", "", "preferred quality (e.g., 1080p, 720p); falls back to highest if not found")
	rootCmd.PersistentFlags().BoolVarP(&forceFlag, "force", "f", false, "force overwrite if output file exists")

	return rootCmd
}

func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := NewRootCmd().ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
