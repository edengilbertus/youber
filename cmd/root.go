package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var outputFlag string

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "youber [url]",
		Short: "YOUBER is a YouTube Live Stream Downloader",
		Long:  `A command line tool to download YouTube live streams and mux them into MKV files.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			url := args[0]
			fmt.Printf("Downloading: %s\n", url)
			if outputFlag != "" {
				fmt.Printf("Output: %s\n", outputFlag)
			}
			return nil
		},
	}

	rootCmd.PersistentFlags().StringVarP(&outputFlag, "output", "o", "", "output file path")

	return rootCmd
}

func Execute() {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
