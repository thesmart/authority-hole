package main

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "authority-hole",
	Short: "Download and catalog files from URLs with caching and checksums",
	Long: `authority-hole is a CLI tool for downloading and cataloging files from URLs.
It stores files by their SHA256 checksum and maintains a manifest of all downloads.
HTTP caching is supported via ETag and Last-Modified headers.`,
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
