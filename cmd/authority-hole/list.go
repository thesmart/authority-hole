package main

import (
	"fmt"
	"os"
	"sort"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/thesmart/authority-hole/internal/manifest"
)

var listCmd = &cobra.Command{
	Use:   "list <output-dir>",
	Short: "List all downloaded files",
	Long:  `Prints manifest contents in a human-readable table format.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	outputDir := args[0]

	m, err := manifest.Load(outputDir)
	if err != nil {
		return fmt.Errorf("loading manifest: %w", err)
	}

	if len(m) == 0 {
		fmt.Println("No downloads found.")
		return nil
	}

	// Sort entries by download time
	entries := make([]manifest.Entry, 0, len(m))
	for _, entry := range m {
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].DownloadedAt.Before(entries[j].DownloadedAt)
	})

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "CHECKSUM\tMIME\tSIZE\tDOWNLOADED\tURL")
	for _, entry := range entries {
		fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%s\n",
			entry.Checksum,
			entry.MimeType,
			entry.ByteLength,
			entry.DownloadedAt.Format("2006-01-02 15:04"),
			entry.FinalURL,
		)
	}
	w.Flush()

	return nil
}
