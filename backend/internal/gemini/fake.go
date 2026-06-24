package gemini

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"strings"
)

// FakeClient is a deterministic, offline Client used by the unit-test suite
// (and as a degraded fallback when no API key is present). It must produce
// stable output so tests are reproducible in CI with no network and no key.
//
// Embeddings are bag-of-words vectors over a fixed hashed vocabulary: each
// token is hashed into a bucket and contributes to that dimension. Texts that
// share words land near each other under cosine similarity, which is exactly
// the property retrieval tests need — without any model.
type FakeClient struct {
	Dim int

	// GenerateFunc, if set, overrides the default canned generation, letting
	// handler tests assert specific answer/citation behaviour.
	GenerateFunc func(ctx context.Context, systemInstruction, prompt string) (string, error)
}

// NewFake returns a FakeClient with the given embedding dimensionality.
// A dim of 0 defaults to 64, which is plenty to separate small test corpora.
func NewFake(dim int) *FakeClient {
	if dim <= 0 {
		dim = 64
	}
	return &FakeClient{Dim: dim}
}

// Embed produces deterministic hashed bag-of-words vectors. docMode is ignored
// (the fake is symmetric) so query and document embeddings remain comparable.
func (f *FakeClient) Embed(_ context.Context, texts []string, _ bool) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i, t := range texts {
		out[i] = f.embedOne(t)
	}
	return out, nil
}

func (f *FakeClient) embedOne(text string) []float32 {
	vec := make([]float32, f.Dim)
	for _, tok := range tokenize(text) {
		h := sha256.Sum256([]byte(tok))
		bucket := binary.BigEndian.Uint32(h[:4]) % uint32(f.Dim)
		// A second hashed byte sets the sign, spreading tokens across the
		// space instead of piling everything onto the positive orthant.
		sign := float32(1)
		if h[4]%2 == 0 {
			sign = -1
		}
		vec[bucket] += sign
	}
	// L2-normalise so cosine similarity is well-conditioned. Empty text yields
	// a zero vector, which Cosine treats as "no signal".
	var norm float64
	for _, v := range vec {
		norm += float64(v) * float64(v)
	}
	if norm > 0 {
		inv := float32(1 / math.Sqrt(norm))
		for j := range vec {
			vec[j] *= inv
		}
	}
	return vec
}

// Generate returns either the injected GenerateFunc output or a deterministic
// canned answer that echoes the question, so handler tests have something to
// assert against without a model.
func (f *FakeClient) Generate(ctx context.Context, systemInstruction, prompt string) (string, error) {
	if f.GenerateFunc != nil {
		return f.GenerateFunc(ctx, systemInstruction, prompt)
	}
	return "Based on the provided documents, here is a grounded answer. [1]", nil
}

func tokenize(s string) []string {
	s = strings.ToLower(s)
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9')
	})
	return fields
}
