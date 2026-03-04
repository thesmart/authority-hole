package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Entry represents a single downloaded file record.
type Entry struct {
	Checksum     string    `json:"checksum"`
	Body         string    `json:"body"`
	MimeType     string    `json:"mimeType"`
	ByteLength   int64     `json:"byteLength"`
	DownloadedAt time.Time `json:"downloadedAt"`
	RequestedURL string    `json:"requestedUrl"`
	FinalURL     string    `json:"finalUrl"`
}

// Manifest is a map of checksum to entry.
type Manifest map[string]Entry

// Load reads the manifest.json from the given directory.
// Returns an empty manifest if the file does not exist.
func Load(dir string) (Manifest, error) {
	path := filepath.Join(dir, "manifest.json")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return make(Manifest), nil
	}
	if err != nil {
		return nil, err
	}

	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// Save writes the manifest to manifest.json in the given directory.
func (m Manifest) Save(dir string) error {
	path := filepath.Join(dir, "manifest.json")
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Add adds or updates an entry in the manifest.
func (m Manifest) Add(entry Entry) {
	m[entry.Checksum] = entry
}

// FindByFinalURL returns the entry with the given final URL, or nil if not found.
func (m Manifest) FindByFinalURL(url string) *Entry {
	for _, entry := range m {
		if entry.FinalURL == url {
			return &entry
		}
	}
	return nil
}
