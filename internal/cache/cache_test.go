package cache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEmpty(t *testing.T) {
	dir := t.TempDir()

	c, err := Load(dir)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(c) != 0 {
		t.Errorf("Load() returned non-empty cache: %v", c)
	}
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()

	c := make(Cache)
	c.Set("https://example.com/file", Entry{Type: "etag", Value: "\"abc123\""})

	if err := c.Save(dir); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Verify file exists
	path := filepath.Join(dir, "cache.json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatal("cache.json was not created")
	}

	// Load and verify
	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(loaded) != 1 {
		t.Fatalf("Load() returned %d entries, want 1", len(loaded))
	}

	got, ok := loaded.Get("https://example.com/file")
	if !ok {
		t.Fatal("Get() returned false for existing entry")
	}
	if got.Type != "etag" {
		t.Errorf("Type = %q, want etag", got.Type)
	}
	if got.Value != "\"abc123\"" {
		t.Errorf("Value = %q, want \"abc123\"", got.Value)
	}
}

func TestGetMissing(t *testing.T) {
	c := make(Cache)

	_, ok := c.Get("https://example.com/missing")
	if ok {
		t.Error("Get() returned true for missing entry")
	}
}

func TestSetOverwrites(t *testing.T) {
	c := make(Cache)

	c.Set("https://example.com/file", Entry{Type: "etag", Value: "v1"})
	c.Set("https://example.com/file", Entry{Type: "last-modified", Value: "v2"})

	got, _ := c.Get("https://example.com/file")
	if got.Type != "last-modified" {
		t.Errorf("Type = %q, want last-modified", got.Type)
	}
	if got.Value != "v2" {
		t.Errorf("Value = %q, want v2", got.Value)
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache.json")

	if err := os.WriteFile(path, []byte("not json"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(dir)
	if err == nil {
		t.Error("Load() expected error for invalid JSON")
	}
}
