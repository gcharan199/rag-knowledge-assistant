// Package gemini is the ONLY package that imports the genai SDK. It exposes
// a tiny Client interface so the rest of the system (rag, api) depends on an
// abstraction and tests can inject a deterministic fake. This is the single
// mockable seam where the application meets the outside world.
package gemini

import "context"

// Client is the minimal surface the RAG pipeline needs from an LLM provider.
// Keeping it this small is what makes the system testable without an API key.
type Client interface {
	// Embed returns one embedding vector per input string, in order.
	// docMode selects the task type: true for stored documents
	// (RETRIEVAL_DOCUMENT), false for queries (RETRIEVAL_QUERY). Matching the
	// task type to the use is what makes asymmetric retrieval work well.
	Embed(ctx context.Context, texts []string, docMode bool) ([][]float32, error)

	// Generate produces a single completion for the assembled prompt. The
	// system instruction constrains the model to answer only from context.
	Generate(ctx context.Context, systemInstruction, prompt string) (string, error)
}
