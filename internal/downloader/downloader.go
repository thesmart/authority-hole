package downloader

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/thesmart/authority-hole/internal/cache"
	"github.com/thesmart/authority-hole/internal/manifest"
)

// HTTPClient is an interface for making HTTP requests.
// This allows for easy mocking in tests.
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// DefaultClient returns an HTTP client configured for downloading.
func DefaultClient() HTTPClient {
	return &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects (max 10)")
			}
			return nil
		},
	}
}

// Result contains the outcome of a download operation.
type Result struct {
	Checksum   string
	MimeType   string
	ByteLength int64
	FinalURL   string
	CacheEntry cache.Entry
	WasCached  bool
	IsNew      bool
	FilePath   string
}

// Options configures the download behavior.
type Options struct {
	ExpectedMIME string
	Force        bool
	OutputDir    string
	RequestedURL string
}

// Download fetches a URL and stores it by checksum.
func Download(client HTTPClient, opts Options, existingCache cache.Cache) (*Result, error) {
	req, err := http.NewRequest("GET", opts.RequestedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	finalURL := resp.Request.URL.String()

	// Validate MIME type if specified
	if opts.ExpectedMIME != "" && opts.ExpectedMIME != "*" {
		contentType := resp.Header.Get("Content-Type")
		// Extract just the MIME type (before any parameters like charset)
		mimeType := strings.Split(contentType, ";")[0]
		mimeType = strings.TrimSpace(mimeType)
		if mimeType != opts.ExpectedMIME {
			return nil, fmt.Errorf("MIME type mismatch: expected %q, got %q", opts.ExpectedMIME, mimeType)
		}
	}

	// Check cache
	if !opts.Force {
		if cachedEntry, ok := existingCache.Get(finalURL); ok {
			var headerValue string
			if cachedEntry.Type == "etag" {
				headerValue = resp.Header.Get("ETag")
			} else if cachedEntry.Type == "last-modified" {
				headerValue = resp.Header.Get("Last-Modified")
			}
			if headerValue != "" && headerValue == cachedEntry.Value {
				return &Result{
					FinalURL:  finalURL,
					WasCached: true,
				}, nil
			}
		}
	}

	// Create temp file for download
	tempFile, err := os.CreateTemp(opts.OutputDir, ".download-*")
	if err != nil {
		return nil, fmt.Errorf("creating temp file: %w", err)
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath) // Clean up on error

	// Stream body while computing hash
	hasher := sha256.New()
	writer := io.MultiWriter(tempFile, hasher)
	byteLength, err := io.Copy(writer, resp.Body)
	if err != nil {
		tempFile.Close()
		return nil, fmt.Errorf("downloading body: %w", err)
	}
	tempFile.Close()

	checksum := hex.EncodeToString(hasher.Sum(nil))

	// Create checksum directory and move file
	checksumDir := filepath.Join(opts.OutputDir, checksum)
	if err := os.MkdirAll(checksumDir, 0755); err != nil {
		return nil, fmt.Errorf("creating checksum directory: %w", err)
	}

	finalPath := filepath.Join(checksumDir, "raw")
	isNew := true
	if _, err := os.Stat(finalPath); err == nil {
		// File already exists, not new
		isNew = false
		os.Remove(tempPath) // Clean up temp file
	} else {
		if err := os.Rename(tempPath, finalPath); err != nil {
			return nil, fmt.Errorf("moving file to final location: %w", err)
		}
	}

	// Determine content type
	contentType := resp.Header.Get("Content-Type")
	mimeType := strings.Split(contentType, ";")[0]
	mimeType = strings.TrimSpace(mimeType)

	// Build cache entry
	var cacheEntry cache.Entry
	if etag := resp.Header.Get("ETag"); etag != "" {
		cacheEntry = cache.Entry{Type: "etag", Value: etag}
	} else if lastMod := resp.Header.Get("Last-Modified"); lastMod != "" {
		cacheEntry = cache.Entry{Type: "last-modified", Value: lastMod}
	}

	return &Result{
		Checksum:   checksum,
		MimeType:   mimeType,
		ByteLength: byteLength,
		FinalURL:   finalURL,
		CacheEntry: cacheEntry,
		WasCached:  false,
		IsNew:      isNew,
		FilePath:   finalPath,
	}, nil
}

// BuildManifestEntry creates a manifest entry from a download result.
func BuildManifestEntry(result *Result, requestedURL string) manifest.Entry {
	return manifest.Entry{
		Checksum:     result.Checksum,
		Body:         result.Checksum + "/raw",
		MimeType:     result.MimeType,
		ByteLength:   result.ByteLength,
		DownloadedAt: time.Now().UTC(),
		RequestedURL: requestedURL,
		FinalURL:     result.FinalURL,
	}
}
