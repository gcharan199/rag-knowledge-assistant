package store

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// JSONFilePersister persists the corpus as a single JSON file. It is a
// deliberately simple "good enough for a single node" durability layer:
// the whole corpus is rewritten on each save. For larger corpora the
// VectorStore interface is the seam to swap in a real database.
type JSONFilePersister struct {
	Path string
}

// NewJSONFilePersister returns a persister writing to path. An empty path
// yields a nil persister, signalling "no persistence" to the store.
func NewJSONFilePersister(path string) *JSONFilePersister {
	if path == "" {
		return nil
	}
	return &JSONFilePersister{Path: path}
}

// Load reads the corpus from disk. A missing file is not an error: it simply
// means an empty corpus (first boot).
func (p *JSONFilePersister) Load() ([]Chunk, error) {
	data, err := os.ReadFile(p.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return nil, nil
	}
	var chunks []Chunk
	if err := json.Unmarshal(data, &chunks); err != nil {
		return nil, err
	}
	return chunks, nil
}

// Save atomically writes the corpus to disk by writing to a temp file and
// renaming, so a crash mid-write cannot corrupt the existing snapshot.
func (p *JSONFilePersister) Save(chunks []Chunk) error {
	if dir := filepath.Dir(p.Path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	data, err := json.Marshal(chunks)
	if err != nil {
		return err
	}
	tmp := p.Path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p.Path)
}
