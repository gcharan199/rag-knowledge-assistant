// Package config loads runtime configuration from the environment.
//
// Everything the server needs to boot lives here so that wiring in
// cmd/server stays declarative. Defaults are chosen so the binary runs
// out of the box for everything except the Gemini API key, which has no
// safe default and must be supplied by the operator.
package config

import (
	"os"
	"strconv"
	"time"
)

// Config is the fully-resolved runtime configuration.
type Config struct {
	// Port is the TCP port the HTTP server listens on.
	Port string

	// GeminiAPIKey authenticates calls to the Gemini API. Empty means the
	// real Gemini client cannot be constructed; the server still boots so
	// that /api/health works and tests can run with a fake client.
	GeminiAPIKey string

	// EmbedModel is the Gemini embedding model id (e.g. gemini-embedding-001).
	EmbedModel string

	// GenModel is the Gemini generation model id (e.g. gemini-2.5-flash).
	GenModel string

	// EmbedDim, when > 0, truncates embeddings to this many dimensions via
	// the SDK's OutputDimensionality. 0 means "use the model default".
	EmbedDim int

	// AbstainThreshold is the minimum top-1 cosine similarity required for
	// the system to attempt an answer. Below it, the assistant abstains.
	AbstainThreshold float64

	// DefaultTopK is the number of chunks retrieved per query when the
	// request does not specify one.
	DefaultTopK int

	// ChunkSize / ChunkOverlap control character-based chunking.
	ChunkSize    int
	ChunkOverlap int

	// PersistPath, when non-empty, is a JSON file the in-memory store loads
	// from at boot and saves to after each ingest.
	PersistPath string

	// CORSAllowedOrigin is the single browser origin allowed to call the API.
	// "*" allows any origin (convenient for local dev).
	CORSAllowedOrigin string

	// RequestTimeout bounds the duration of a single inbound request.
	RequestTimeout time.Duration
}

// Load reads configuration from the environment, applying sensible defaults.
// It never fails: a missing API key is tolerated so the process can still
// serve health checks and so the test suite needs no environment at all.
func Load() Config {
	return Config{
		Port:              getenv("PORT", "8080"),
		GeminiAPIKey:      os.Getenv("GEMINI_API_KEY"),
		EmbedModel:        getenv("GEMINI_EMBED_MODEL", "gemini-embedding-001"),
		GenModel:          getenv("GEMINI_MODEL", "gemini-2.5-flash"),
		EmbedDim:          getenvInt("GEMINI_EMBED_DIM", 768),
		AbstainThreshold:  getenvFloat("RAG_ABSTAIN_THRESHOLD", 0.55),
		DefaultTopK:       getenvInt("RAG_DEFAULT_TOPK", 4),
		ChunkSize:         getenvInt("RAG_CHUNK_SIZE", 900),
		ChunkOverlap:      getenvInt("RAG_CHUNK_OVERLAP", 150),
		PersistPath:       os.Getenv("RAG_PERSIST_PATH"),
		CORSAllowedOrigin: getenv("CORS_ALLOWED_ORIGIN", "*"),
		RequestTimeout:    time.Duration(getenvInt("REQUEST_TIMEOUT_SECONDS", 60)) * time.Second,
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func getenvFloat(key string, def float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}
