package manifest

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadEmpty(t *testing.T) {
	dir := t.TempDir()

	m, err := Load(dir)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(m) != 0 {
		t.Errorf("Load() returned non-empty manifest: %v", m)
	}
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()

	m := make(Manifest)
	entry := Entry{
		Checksum:     "abc123",
		Body:         "abc123/raw",
		MimeType:     "application/json",
		ByteLength:   100,
		DownloadedAt: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
		RequestedURL: "https://example.com/file",
		FinalURL:     "https://example.com/file",
	}
	m.Add(entry)

	if err := m.Save(dir); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Verify file exists
	path := filepath.Join(dir, "manifest.json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatal("manifest.json was not created")
	}

	// Load and verify
	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(loaded) != 1 {
		t.Fatalf("Load() returned %d entries, want 1", len(loaded))
	}

	got, ok := loaded["abc123"]
	if !ok {
		t.Fatal("Load() missing entry for checksum abc123")
	}
	if got.Checksum != entry.Checksum {
		t.Errorf("Checksum = %q, want %q", got.Checksum, entry.Checksum)
	}
	if got.Body != entry.Body {
		t.Errorf("Body = %q, want %q", got.Body, entry.Body)
	}
	if got.MimeType != entry.MimeType {
		t.Errorf("MimeType = %q, want %q", got.MimeType, entry.MimeType)
	}
	if got.ByteLength != entry.ByteLength {
		t.Errorf("ByteLength = %d, want %d", got.ByteLength, entry.ByteLength)
	}
	if got.RequestedURL != entry.RequestedURL {
		t.Errorf("RequestedURL = %q, want %q", got.RequestedURL, entry.RequestedURL)
	}
	if got.FinalURL != entry.FinalURL {
		t.Errorf("FinalURL = %q, want %q", got.FinalURL, entry.FinalURL)
	}
}

func TestAddOverwrites(t *testing.T) {
	m := make(Manifest)

	m.Add(Entry{Checksum: "abc", MimeType: "text/plain"})
	m.Add(Entry{Checksum: "abc", MimeType: "application/json"})

	if len(m) != 1 {
		t.Errorf("expected 1 entry, got %d", len(m))
	}
	if m["abc"].MimeType != "application/json" {
		t.Errorf("MimeType = %q, want application/json", m["abc"].MimeType)
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest.json")

	if err := os.WriteFile(path, []byte("not json"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(dir)
	if err == nil {
		t.Error("Load() expected error for invalid JSON")
	}
}

func TestFindByFinalURL(t *testing.T) {
	m := make(Manifest)
	m.Add(Entry{Checksum: "abc", FinalURL: "https://example.com/a"})
	m.Add(Entry{Checksum: "def", FinalURL: "https://example.com/b"})

	// Found
	found := m.FindByFinalURL("https://example.com/b")
	if found == nil {
		t.Fatal("FindByFinalURL() returned nil for existing URL")
	}
	if found.Checksum != "def" {
		t.Errorf("Checksum = %q, want def", found.Checksum)
	}

	// Not found
	notFound := m.FindByFinalURL("https://example.com/missing")
	if notFound != nil {
		t.Error("FindByFinalURL() should return nil for missing URL")
	}
}
