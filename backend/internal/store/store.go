// Package store defines the vector-store abstraction used by the RAG
// pipeline and ships an in-memory implementation backed by brute-force
// cosine similarity.
//
// The VectorStore interface is the single seam a production deployment
// would swap to back the system with Qdrant, pgvector, or similar. The
// in-memory store keeps the build cgo-free and portable, which is the
// right default for a corpus that fits in RAM.
package store

import (
	"context"
	"errors"
	"sort"
	"sync"
)

// Chunk is a single embedded slice of a document plus the metadata needed
// to cite it back to the user.
type Chunk struct {
	ID         string    `json:"id"`
	DocID      string    `json:"docId"`
	DocTitle   string    `json:"docTitle"`
	ChunkIndex int       `json:"chunkIndex"`
	Text       string    `json:"text"`
	Embedding  []float32 `json:"embedding"`
}

// Scored pairs a chunk with its similarity to a query vector.
type Scored struct {
	Chunk Chunk
	Score float64
}

// Document is a lightweight summary of an ingested document, used to render
// the "ingested documents" list in the UI without shipping every embedding.
type Document struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	ChunkCount int    `json:"chunkCount"`
}

// ErrDimensionMismatch is returned when a query vector's length does not
// match the dimensionality of the stored vectors.
var ErrDimensionMismatch = errors.New("store: query/embedding dimension mismatch")

// VectorStore is the abstraction the rest of the system depends on. A
// production build can satisfy this with Qdrant or pgvector without
// touching the RAG or API layers.
type VectorStore interface {
	// Add stores a batch of chunks (typically all chunks of one document).
	Add(ctx context.Context, chunks []Chunk) error

	// Search returns the topK chunks most similar to query, ordered by
	// descending cosine similarity.
	Search(ctx context.Context, query []float32, topK int) ([]Scored, error)

	// Documents returns a summary of every ingested document.
	Documents(ctx context.Context) ([]Document, error)

	// Len reports the total number of stored chunks.
	Len(ctx context.Context) (int, error)
}

// MemoryStore is a thread-safe, in-memory VectorStore. Searches are O(n)
// over the corpus, which is the correct trade-off for the small/medium
// corpora this project targets: zero external dependencies, exact results.
type MemoryStore struct {
	mu     sync.RWMutex
	chunks []Chunk
	// docOrder preserves first-seen ordering of documents for stable listing.
	docOrder []string
	persist  Persister
}

// Persister optionally durably stores the corpus. Implementations must be
// safe to call while the MemoryStore holds its own lock is NOT required;
// MemoryStore calls Save outside its critical section.
type Persister interface {
	Save(chunks []Chunk) error
	Load() ([]Chunk, error)
}

// NewMemoryStore creates an empty in-memory store. If a non-nil persister
// is supplied, any previously persisted chunks are loaded immediately.
func NewMemoryStore(p Persister) (*MemoryStore, error) {
	s := &MemoryStore{persist: p}
	if p != nil {
		loaded, err := p.Load()
		if err != nil {
			return nil, err
		}
		s.chunks = loaded
		seen := map[string]bool{}
		for _, c := range loaded {
			if !seen[c.DocID] {
				seen[c.DocID] = true
				s.docOrder = append(s.docOrder, c.DocID)
			}
		}
	}
	return s, nil
}

// Add appends chunks to the corpus and, if configured, persists the full
// corpus to disk. Persistence happens outside the lock so a slow disk does
// not block concurrent reads.
func (s *MemoryStore) Add(_ context.Context, chunks []Chunk) error {
	if len(chunks) == 0 {
		return nil
	}
	s.mu.Lock()
	seen := map[string]bool{}
	for _, id := range s.docOrder {
		seen[id] = true
	}
	for _, c := range chunks {
		if !seen[c.DocID] {
			seen[c.DocID] = true
			s.docOrder = append(s.docOrder, c.DocID)
		}
	}
	s.chunks = append(s.chunks, chunks...)
	snapshot := make([]Chunk, len(s.chunks))
	copy(snapshot, s.chunks)
	s.mu.Unlock()

	if s.persist != nil {
		return s.persist.Save(snapshot)
	}
	return nil
}

// Search performs an exact brute-force cosine nearest-neighbour scan.
func (s *MemoryStore) Search(_ context.Context, query []float32, topK int) ([]Scored, error) {
	if topK <= 0 {
		return nil, nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	scored := make([]Scored, 0, len(s.chunks))
	for _, c := range s.chunks {
		if len(c.Embedding) != len(query) {
			return nil, ErrDimensionMismatch
		}
		scored = append(scored, Scored{Chunk: c, Score: Cosine(query, c.Embedding)})
	}

	// Sort by score desc; ties broken by (docId, chunkIndex) for determinism,
	// which keeps tests and the eval suite stable across runs.
	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].Score != scored[j].Score {
			return scored[i].Score > scored[j].Score
		}
		if scored[i].Chunk.DocID != scored[j].Chunk.DocID {
			return scored[i].Chunk.DocID < scored[j].Chunk.DocID
		}
		return scored[i].Chunk.ChunkIndex < scored[j].Chunk.ChunkIndex
	})

	if topK > len(scored) {
		topK = len(scored)
	}
	return scored[:topK], nil
}

// Documents returns a per-document summary in first-seen order.
func (s *MemoryStore) Documents(_ context.Context) ([]Document, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	counts := map[string]int{}
	titles := map[string]string{}
	for _, c := range s.chunks {
		counts[c.DocID]++
		titles[c.DocID] = c.DocTitle
	}
	docs := make([]Document, 0, len(s.docOrder))
	for _, id := range s.docOrder {
		docs = append(docs, Document{ID: id, Title: titles[id], ChunkCount: counts[id]})
	}
	return docs, nil
}

// Len reports the total stored chunk count.
func (s *MemoryStore) Len(_ context.Context) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.chunks), nil
}
