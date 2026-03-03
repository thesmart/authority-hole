package downloader

import (
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thesmart/authority-hole/internal/cache"
)

// mockHTTPClient implements HTTPClient for testing without network access.
type mockHTTPClient struct {
	response *http.Response
	err      error
}

func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	if m.err != nil {
		return nil, m.err
	}
	// Set the request on the response so finalURL works correctly
	m.response.Request = req
	return m.response, nil
}

// newMockResponse creates an HTTP response with the given body and headers.
func newMockResponse(statusCode int, body string, headers map[string]string) *http.Response {
	resp := &http.Response{
		StatusCode: statusCode,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
		Request:    &http.Request{URL: &url.URL{Scheme: "https", Host: "example.com", Path: "/file"}},
	}
	for k, v := range headers {
		resp.Header.Set(k, v)
	}
	return resp
}

func TestDownloadSuccess(t *testing.T) {
	dir := t.TempDir()
	body := "Test content for download"

	client := &mockHTTPClient{
		response: newMockResponse(200, body, map[string]string{
			"Content-Type": "text/plain",
			"ETag":         "\"test-etag\"",
		}),
	}

	result, err := Download(client, Options{
		OutputDir:    dir,
		RequestedURL: "https://example.com/file",
	}, make(cache.Cache))

	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}
	if result.WasCached {
		t.Error("WasCached = true, want false")
	}
	if !result.IsNew {
		t.Error("IsNew = false, want true")
	}
	if result.MimeType != "text/plain" {
		t.Errorf("MimeType = %q, want text/plain", result.MimeType)
	}
	if result.ByteLength != int64(len(body)) {
		t.Errorf("ByteLength = %d, want %d", result.ByteLength, len(body))
	}
	if result.CacheEntry.Type != "etag" {
		t.Errorf("CacheEntry.Type = %q, want etag", result.CacheEntry.Type)
	}
	if result.CacheEntry.Value != "\"test-etag\"" {
		t.Errorf("CacheEntry.Value = %q, want \"test-etag\"", result.CacheEntry.Value)
	}

	// Verify file was written
	rawPath := filepath.Join(dir, result.Checksum, "raw")
	content, err := os.ReadFile(rawPath)
	if err != nil {
		t.Fatalf("reading raw file: %v", err)
	}
	if string(content) != body {
		t.Errorf("file content = %q, want %q", string(content), body)
	}
}

func TestDownloadWithLastModified(t *testing.T) {
	dir := t.TempDir()

	client := &mockHTTPClient{
		response: newMockResponse(200, "content", map[string]string{
			"Content-Type":  "text/plain",
			"Last-Modified": "Wed, 21 Oct 2025 07:28:00 GMT",
		}),
	}

	result, err := Download(client, Options{
		OutputDir:    dir,
		RequestedURL: "https://example.com/file",
	}, make(cache.Cache))

	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}
	if result.CacheEntry.Type != "last-modified" {
		t.Errorf("CacheEntry.Type = %q, want last-modified", result.CacheEntry.Type)
	}
	if result.CacheEntry.Value != "Wed, 21 Oct 2025 07:28:00 GMT" {
		t.Errorf("CacheEntry.Value = %q, want Wed, 21 Oct 2025 07:28:00 GMT", result.CacheEntry.Value)
	}
}

func TestDownloadMIMEValidation(t *testing.T) {
	dir := t.TempDir()

	client := &mockHTTPClient{
		response: newMockResponse(200, "{}", map[string]string{
			"Content-Type": "application/json",
		}),
	}

	// Should succeed with matching MIME
	_, err := Download(client, Options{
		OutputDir:    dir,
		RequestedURL: "https://example.com/file",
		ExpectedMIME: "application/json",
	}, make(cache.Cache))
	if err != nil {
		t.Errorf("Download() with matching MIME error = %v", err)
	}

	// Should fail with mismatched MIME
	client.response = newMockResponse(200, "{}", map[string]string{
		"Content-Type": "application/json",
	})
	_, err = Download(client, Options{
		OutputDir:    dir,
		RequestedURL: "https://example.com/file",
		ExpectedMIME: "text/html",
	}, make(cache.Cache))
	if err == nil {
		t.Error("Download() with mismatched MIME expected error")
	}
	if !strings.Contains(err.Error(), "MIME type mismatch") {
		t.Errorf("error = %q, want to contain 'MIME type mismatch'", err.Error())
	}
}

func TestDownloadMIMEWithCharset(t *testing.T) {
	dir := t.TempDir()

	client := &mockHTTPClient{
		response: newMockResponse(200, "{}", map[string]string{
			"Content-Type": "application/json; charset=utf-8",
		}),
	}

	_, err := Download(client, Options{
		OutputDir:    dir,
		RequestedURL: "https://example.com/file",
		ExpectedMIME: "application/json",
	}, make(cache.Cache))
	if err != nil {
		t.Errorf("Download() error = %v, MIME validation should ignore charset", err)
	}
}

func TestDownloadCached(t *testing.T) {
	dir := t.TempDir()

	client := &mockHTTPClient{
		response: newMockResponse(200, "content", map[string]string{
			"Content-Type": "text/plain",
			"ETag":         "\"same-etag\"",
		}),
	}

	existingCache := make(cache.Cache)
	existingCache.Set("https://example.com/file", cache.Entry{
		Type:  "etag",
		Value: "\"same-etag\"",
	})

	result, err := Download(client, Options{
		OutputDir:    dir,
		RequestedURL: "https://example.com/file",
	}, existingCache)

	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}
	if !result.WasCached {
		t.Error("WasCached = false, want true")
	}
}

func TestDownloadForceBypassesCache(t *testing.T) {
	dir := t.TempDir()

	client := &mockHTTPClient{
		response: newMockResponse(200, "new content", map[string]string{
			"Content-Type": "text/plain",
			"ETag":         "\"same-etag\"",
		}),
	}

	existingCache := make(cache.Cache)
	existingCache.Set("https://example.com/file", cache.Entry{
		Type:  "etag",
		Value: "\"same-etag\"",
	})

	result, err := Download(client, Options{
		OutputDir:    dir,
		RequestedURL: "https://example.com/file",
		Force:        true,
	}, existingCache)

	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}
	if result.WasCached {
		t.Error("WasCached = true, want false (force should bypass cache)")
	}
}

func TestDownloadNon200Status(t *testing.T) {
	dir := t.TempDir()

	client := &mockHTTPClient{
		response: newMockResponse(404, "Not Found", nil),
	}

	_, err := Download(client, Options{
		OutputDir:    dir,
		RequestedURL: "https://example.com/file",
	}, make(cache.Cache))

	if err == nil {
		t.Error("Download() expected error for 404")
	}
	if !strings.Contains(err.Error(), "404") {
		t.Errorf("error = %q, want to contain '404'", err.Error())
	}
}

func TestDownloadExistingFile(t *testing.T) {
	dir := t.TempDir()
	body := "Same content"

	// First download
	client := &mockHTTPClient{
		response: newMockResponse(200, body, map[string]string{
			"Content-Type": "text/plain",
		}),
	}

	result1, err := Download(client, Options{
		OutputDir:    dir,
		RequestedURL: "https://example.com/file",
	}, make(cache.Cache))
	if err != nil {
		t.Fatalf("first Download() error = %v", err)
	}
	if !result1.IsNew {
		t.Error("first download: IsNew = false, want true")
	}

	// Second download with same content (different response, no cache headers)
	client.response = newMockResponse(200, body, map[string]string{
		"Content-Type": "text/plain",
	})

	result2, err := Download(client, Options{
		OutputDir:    dir,
		RequestedURL: "https://example.com/file",
	}, make(cache.Cache))
	if err != nil {
		t.Fatalf("second Download() error = %v", err)
	}
	if result2.IsNew {
		t.Error("second download: IsNew = true, want false (file exists)")
	}
	if result1.Checksum != result2.Checksum {
		t.Error("checksums should match for same content")
	}
}

func TestBuildManifestEntry(t *testing.T) {
	result := &Result{
		Checksum:   "abc123",
		MimeType:   "text/plain",
		ByteLength: 100,
		FinalURL:   "https://example.com/final",
	}

	entry := BuildManifestEntry(result, "https://example.com/redirect")

	if entry.Checksum != "abc123" {
		t.Errorf("Checksum = %q, want abc123", entry.Checksum)
	}
	if entry.Body != "abc123/raw" {
		t.Errorf("Body = %q, want abc123/raw", entry.Body)
	}
	if entry.MimeType != "text/plain" {
		t.Errorf("MimeType = %q, want text/plain", entry.MimeType)
	}
	if entry.ByteLength != 100 {
		t.Errorf("ByteLength = %d, want 100", entry.ByteLength)
	}
	if entry.RequestedURL != "https://example.com/redirect" {
		t.Errorf("RequestedURL = %q, want https://example.com/redirect", entry.RequestedURL)
	}
	if entry.FinalURL != "https://example.com/final" {
		t.Errorf("FinalURL = %q, want https://example.com/final", entry.FinalURL)
	}
	if entry.DownloadedAt.IsZero() {
		t.Error("DownloadedAt should not be zero")
	}
}
