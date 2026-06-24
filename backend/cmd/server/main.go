// Command server boots the RAG Knowledge Assistant HTTP API.
//
// Wiring is intentionally linear and readable: load config, build the store,
// build a Gemini client (falling back to a deterministic fake when no API key
// is present so the binary still runs), assemble the engine and router, then
// serve with graceful shutdown.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gcharan199/rag-knowledge-assistant/internal/api"
	"github.com/gcharan199/rag-knowledge-assistant/internal/config"
	"github.com/gcharan199/rag-knowledge-assistant/internal/gemini"
	"github.com/gcharan199/rag-knowledge-assistant/internal/rag"
	"github.com/gcharan199/rag-knowledge-assistant/internal/store"
)

func main() {
	cfg := config.Load()
	logger := log.New(os.Stdout, "[rag] ", log.LstdFlags|log.Lmsgprefix)

	// Vector store: in-memory, optionally persisted to a JSON file.
	persister := store.NewJSONFilePersister(cfg.PersistPath)
	memStore, err := store.NewMemoryStore(persister)
	if err != nil {
		logger.Fatalf("init store: %v", err)
	}

	// LLM client: real Gemini when a key is configured, otherwise a
	// deterministic offline fake so the server still serves (degraded) and
	// local development needs no key. The choice is logged loudly.
	llm := buildLLMClient(cfg, logger)

	engine := &rag.Engine{
		Store:     memStore,
		LLM:       llm,
		Threshold: cfg.AbstainThreshold,
		DefaultK:  cfg.DefaultTopK,
	}

	srv := api.NewServer(api.Options{
		Engine:     engine,
		Store:      memStore,
		ChunkSize:  cfg.ChunkSize,
		Overlap:    cfg.ChunkOverlap,
		CORSOrigin: cfg.CORSAllowedOrigin,
	})

	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           http.TimeoutHandler(srv.Router(), cfg.RequestTimeout, `{"error":"request timed out"}`),
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Serve in a goroutine so main can block on the shutdown signal.
	go func() {
		logger.Printf("listening on :%s (embed=%s gen=%s threshold=%.2f)",
			cfg.Port, cfg.EmbedModel, cfg.GenModel, cfg.AbstainThreshold)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatalf("server error: %v", err)
		}
	}()

	// Block until an interrupt/terminate signal, then drain in-flight requests.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	logger.Println("shutdown signal received, draining...")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Printf("graceful shutdown failed: %v", err)
	}
	logger.Println("stopped")
}

// buildLLMClient returns the real Gemini client when an API key is present,
// otherwise a deterministic fake. Running without a key is a supported but
// clearly-degraded mode: retrieval still works, generation is canned.
func buildLLMClient(cfg config.Config, logger *log.Logger) gemini.Client {
	if cfg.GeminiAPIKey == "" {
		logger.Println("WARNING: GEMINI_API_KEY not set — using deterministic FAKE LLM client (no real answers). Set the key for production.")
		return gemini.NewFake(cfg.EmbedDim)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	client, err := gemini.New(ctx, gemini.Config{
		APIKey:     cfg.GeminiAPIKey,
		EmbedModel: cfg.EmbedModel,
		GenModel:   cfg.GenModel,
		EmbedDim:   cfg.EmbedDim,
	})
	if err != nil {
		logger.Fatalf("init gemini client: %v", err)
	}
	logger.Println("Gemini client initialised")
	return client
}
