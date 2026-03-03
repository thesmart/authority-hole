package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Entry represents cached HTTP headers for a URL.
type Entry struct {
	Type  string `json:"type"`  // "etag" or "last-modified"
	Value string `json:"value"` // Header value
}

// Cache is a map of final URL to cache entry.
type Cache map[string]Entry

// Load reads the cache.json from the given directory.
// Returns an empty cache if the file does not exist.
func Load(dir string) (Cache, error) {
	path := filepath.Join(dir, "cache.json")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return make(Cache), nil
	}
	if err != nil {
		return nil, err
	}

	var c Cache
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return c, nil
}

// Save writes the cache to cache.json in the given directory.
func (c Cache) Save(dir string) error {
	path := filepath.Join(dir, "cache.json")
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Set adds or updates a cache entry for a URL.
func (c Cache) Set(url string, entry Entry) {
	c[url] = entry
}

// Get retrieves a cache entry for a URL.
// Returns the entry and true if found, or zero value and false if not.
func (c Cache) Get(url string) (Entry, bool) {
	entry, ok := c[url]
	return entry, ok
}
