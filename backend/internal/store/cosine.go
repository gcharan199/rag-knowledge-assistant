package store

import "math"

// Cosine returns the cosine similarity of two equal-length vectors, a value
// in [-1, 1] where 1 means identical direction. If either vector has zero
// magnitude (or the lengths differ) it returns 0, which the retrieval layer
// treats as "no signal" and which the abstention rule will reject.
//
// Embeddings from Gemini are not guaranteed to be unit-normalised, so we
// divide by the product of magnitudes rather than assuming ||v|| == 1.
func Cosine(a, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		av, bv := float64(a[i]), float64(b[i])
		dot += av * bv
		na += av * av
		nb += bv * bv
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}
