package store

import (
	"context"
	"math"
	"path/filepath"
	"testing"
)

func TestCosine(t *testing.T) {
	tests := []struct {
		name string
		a, b []float32
		want float64
	}{
		{"identical", []float32{1, 0, 0}, []float32{1, 0, 0}, 1},
		{"orthogonal", []float32{1, 0}, []float32{0, 1}, 0},
		{"opposite", []float32{1, 0}, []float32{-1, 0}, -1},
		{"unnormalised same dir", []float32{2, 0}, []float32{5, 0}, 1},
		{"zero vector", []float32{0, 0}, []float32{1, 1}, 0},
		{"mismatched length", []float32{1, 0}, []float32{1}, 0},
		{"empty", []float32{}, []float32{}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Cosine(tt.a, tt.b)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("Cosine(%v,%v)=%v want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

// TestSearchOrdering verifies retrieval returns chunks in descending similarity
// and respects topK. This is the core retrieval-correctness guarantee.
func TestSearchOrdering(t *testing.T) {
	s, err := NewMemoryStore(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	chunks := []Chunk{
		{ID: "a#0", DocID: "a", DocTitle: "A", ChunkIndex: 0, Text: "x", Embedding: []float32{1, 0, 0}},
		{ID: "b#0", DocID: "b", DocTitle: "B", ChunkIndex: 0, Text: "y", Embedding: []float32{0.8, 0.2, 0}},
		{ID: "c#0", DocID: "c", DocTitle: "C", ChunkIndex: 0, Text: "z", Embedding: []float32{0, 1, 0}},
	}
	if err := s.Add(ctx, chunks); err != nil {
		t.Fatal(err)
	}

	hits, err := s.Search(ctx, []float32{1, 0, 0}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 2 {
		t.Fatalf("want 2 hits, got %d", len(hits))
	}
	if hits[0].Chunk.DocID != "a" || hits[1].Chunk.DocID != "b" {
		t.Fatalf("wrong ordering: got %s then %s", hits[0].Chunk.DocID, hits[1].Chunk.DocID)
	}
	if hits[0].Score < hits[1].Score {
		t.Fatalf("scores not descending: %v < %v", hits[0].Score, hits[1].Score)
	}
}

func TestSearchTopKLargerThanCorpus(t *testing.T) {
	s, _ := NewMemoryStore(nil)
	ctx := context.Background()
	_ = s.Add(ctx, []Chunk{{ID: "a#0", DocID: "a", Embedding: []float32{1, 0}}})
	hits, err := s.Search(ctx, []float32{1, 0}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("want 1 hit clamped, got %d", len(hits))
	}
}

func TestSearchDimensionMismatch(t *testing.T) {
	s, _ := NewMemoryStore(nil)
	ctx := context.Background()
	_ = s.Add(ctx, []Chunk{{ID: "a#0", DocID: "a", Embedding: []float32{1, 0, 0}}})
	if _, err := s.Search(ctx, []float32{1, 0}, 1); err != ErrDimensionMismatch {
		t.Fatalf("want ErrDimensionMismatch, got %v", err)
	}
}

func TestDocumentsSummary(t *testing.T) {
	s, _ := NewMemoryStore(nil)
	ctx := context.Background()
	_ = s.Add(ctx, []Chunk{
		{ID: "a#0", DocID: "a", DocTitle: "Alpha", ChunkIndex: 0, Embedding: []float32{1}},
		{ID: "a#1", DocID: "a", DocTitle: "Alpha", ChunkIndex: 1, Embedding: []float32{1}},
		{ID: "b#0", DocID: "b", DocTitle: "Beta", ChunkIndex: 0, Embedding: []float32{1}},
	})
	docs, _ := s.Documents(ctx)
	if len(docs) != 2 {
		t.Fatalf("want 2 docs, got %d", len(docs))
	}
	if docs[0].ID != "a" || docs[0].ChunkCount != 2 || docs[0].Title != "Alpha" {
		t.Fatalf("unexpected doc[0]: %+v", docs[0])
	}
	if docs[1].ID != "b" || docs[1].ChunkCount != 1 {
		t.Fatalf("unexpected doc[1]: %+v", docs[1])
	}
}

// TestPersistenceRoundTrip ensures a corpus survives a save/load cycle, which
// is the contract the JSON persister promises.
func TestPersistenceRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "corpus.json")
	p := NewJSONFilePersister(path)
	ctx := context.Background()

	s1, err := NewMemoryStore(p)
	if err != nil {
		t.Fatal(err)
	}
	want := []Chunk{
		{ID: "a#0", DocID: "a", DocTitle: "Alpha", ChunkIndex: 0, Text: "hello", Embedding: []float32{0.1, 0.2}},
		{ID: "a#1", DocID: "a", DocTitle: "Alpha", ChunkIndex: 1, Text: "world", Embedding: []float32{0.3, 0.4}},
	}
	if err := s1.Add(ctx, want); err != nil {
		t.Fatal(err)
	}

	// New store over the same file should load the persisted corpus.
	s2, err := NewMemoryStore(p)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := s2.Len(ctx)
	if n != 2 {
		t.Fatalf("want 2 chunks after reload, got %d", n)
	}
	docs, _ := s2.Documents(ctx)
	if len(docs) != 1 || docs[0].ChunkCount != 2 {
		t.Fatalf("docs not reconstructed: %+v", docs)
	}
}

func TestPersisterMissingFileIsEmpty(t *testing.T) {
	p := NewJSONFilePersister(filepath.Join(t.TempDir(), "nope.json"))
	chunks, err := p.Load()
	if err != nil {
		t.Fatalf("missing file should not error: %v", err)
	}
	if chunks != nil {
		t.Fatalf("missing file should yield nil, got %v", chunks)
	}
}

func TestEmptyPathYieldsNilPersister(t *testing.T) {
	if NewJSONFilePersister("") != nil {
		t.Fatal("empty path should yield nil persister")
	}
}
