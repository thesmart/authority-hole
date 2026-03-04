package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"

	"github.com/spf13/cobra"
	"github.com/thesmart/authority-hole/internal/cache"
	"github.com/thesmart/authority-hole/internal/downloader"
	"github.com/thesmart/authority-hole/internal/manifest"
)

var downloadMime string
var downloadForce bool

var downloadCmd = &cobra.Command{
	Use:   "download <url> <output-dir>",
	Short: "Download a URL to the output directory",
	Long: `Downloads a URL to the output directory, storing the file by its SHA256 checksum.
The file is cached based on ETag or Last-Modified headers.

Outputs the manifest entry as JSON to stdout for piping to other tools.
Status messages are written to stderr.`,
	Args: cobra.ExactArgs(2),
	RunE: runDownload,
}

func init() {
	downloadCmd.Flags().StringVar(&downloadMime, "mime", "*", "Expected MIME type (* = ignore)")
	downloadCmd.Flags().BoolVar(&downloadForce, "force", false, "Bypass cache, re-download even if cached")
	rootCmd.AddCommand(downloadCmd)
}

func runDownload(cmd *cobra.Command, args []string) error {
	requestedURL := args[0]
	outputDir := args[1]

	// Validate URL format
	if _, err := url.ParseRequestURI(requestedURL); err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	// Validate output directory exists and is writable
	info, err := os.Stat(outputDir)
	if os.IsNotExist(err) {
		return fmt.Errorf("output directory does not exist: %s", outputDir)
	}
	if err != nil {
		return fmt.Errorf("checking output directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("output path is not a directory: %s", outputDir)
	}

	// Load existing cache and manifest
	existingCache, err := cache.Load(outputDir)
	if err != nil {
		return fmt.Errorf("loading cache: %w", err)
	}
	m, err := manifest.Load(outputDir)
	if err != nil {
		return fmt.Errorf("loading manifest: %w", err)
	}

	// Perform download
	result, err := downloader.Download(downloader.DefaultClient(), downloader.Options{
		ExpectedMIME: downloadMime,
		Force:        downloadForce,
		OutputDir:    outputDir,
		RequestedURL: requestedURL,
	}, existingCache)
	if err != nil {
		return err
	}

	var entry manifest.Entry

	// Handle cached response
	if result.WasCached {
		fmt.Fprintln(os.Stderr, "cached")
		// Look up existing entry by final URL
		existing := m.FindByFinalURL(result.FinalURL)
		if existing == nil {
			return fmt.Errorf("cached but no manifest entry found for %s", result.FinalURL)
		}
		entry = *existing
	} else {
		// Build and save new entry
		entry = downloader.BuildManifestEntry(result, requestedURL)
		m.Add(entry)
		if err := m.Save(outputDir); err != nil {
			return fmt.Errorf("saving manifest: %w", err)
		}

		// Update cache if we have cache headers
		if result.CacheEntry.Type != "" {
			existingCache.Set(result.FinalURL, result.CacheEntry)
			if err := existingCache.Save(outputDir); err != nil {
				return fmt.Errorf("saving cache: %w", err)
			}
		}

		if result.IsNew {
			fmt.Fprintln(os.Stderr, "downloaded")
		} else {
			fmt.Fprintln(os.Stderr, "exists")
		}
	}

	// Output manifest entry as JSON to stdout
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(entry)
}
