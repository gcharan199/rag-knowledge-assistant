// Package api wires the RAG engine to HTTP via chi. Handlers are thin: they
// validate input, delegate to the rag.Engine, and serialise the result.
// All business logic lives in internal/rag, keeping this layer easy to read
// and to test with httptest.
package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/gcharan199/rag-knowledge-assistant/internal/rag"
	"github.com/gcharan199/rag-knowledge-assistant/internal/store"
)

// Server holds the dependencies shared by all handlers.
type Server struct {
	engine    *rag.Engine
	store     store.VectorStore
	chunkSize int
	overlap   int
	corsOrigin string
}

// Options configures the Server.
type Options struct {
	Engine     *rag.Engine
	Store      store.VectorStore
	ChunkSize  int
	Overlap    int
	CORSOrigin string
}

// NewServer constructs a Server from its dependencies.
func NewServer(opts Options) *Server {
	return &Server{
		engine:     opts.Engine,
		store:      opts.Store,
		chunkSize:  opts.ChunkSize,
		overlap:    opts.Overlap,
		corsOrigin: opts.CORSOrigin,
	}
}

// Router builds the chi router with middleware and routes mounted under /api.
func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(s.cors)

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", s.handleHealth)
		r.Get("/documents", s.handleDocuments)
		r.Post("/ingest", s.handleIngest)
		r.Post("/query", s.handleQuery)
	})
	return r
}

// ---- request/response DTOs ----

type ingestRequest struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

type ingestResponse struct {
	DocID      string `json:"docId"`
	Title      string `json:"title"`
	ChunkCount int    `json:"chunkCount"`
}

type queryRequest struct {
	Question string `json:"question"`
	TopK     int    `json:"topK"`
}

type healthResponse struct {
	Status string `json:"status"`
	Chunks int    `json:"chunks"`
	Docs   int    `json:"docs"`
}

type documentsResponse struct {
	Documents []store.Document `json:"documents"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// ---- handlers ----

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	n, _ := s.store.Len(r.Context())
	docs, _ := s.store.Documents(r.Context())
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok", Chunks: n, Docs: len(docs)})
}

func (s *Server) handleDocuments(w http.ResponseWriter, r *http.Request) {
	docs, err := s.store.Documents(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list documents")
		return
	}
	if docs == nil {
		docs = []store.Document{}
	}
	writeJSON(w, http.StatusOK, documentsResponse{Documents: docs})
}

// maxBodyBytes caps request bodies (~1 MiB) to bound memory and embedding cost
// from a single ingest. Larger documents should be split client-side.
const maxBodyBytes = 1 << 20

func (s *Server) handleIngest(w http.ResponseWriter, r *http.Request) {
	var req ingestRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Text = strings.TrimSpace(req.Text)
	if req.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	if req.Text == "" {
		writeError(w, http.StatusBadRequest, "text is required")
		return
	}

	docID := newID()
	count, err := s.engine.Ingest(r.Context(), docID, req.Title, req.Text, s.chunkSize, s.overlap)
	if err != nil {
		writeError(w, http.StatusBadGateway, "failed to ingest document: "+err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, ingestResponse{DocID: docID, Title: req.Title, ChunkCount: count})
}

func (s *Server) handleQuery(w http.ResponseWriter, r *http.Request) {
	var req queryRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.Question = strings.TrimSpace(req.Question)
	if req.Question == "" {
		writeError(w, http.StatusBadRequest, "question is required")
		return
	}
	if req.TopK < 0 || req.TopK > 20 {
		writeError(w, http.StatusBadRequest, "topK must be between 0 and 20")
		return
	}

	// If the corpus is empty, abstain immediately — there is nothing to ground
	// an answer in, and we should never fabricate one.
	if n, _ := s.store.Len(r.Context()); n == 0 {
		writeJSON(w, http.StatusOK, rag.Answer{Answer: rag.AbstainAnswer, Sources: []rag.Source{}, Abstained: true})
		return
	}

	ans, err := s.engine.Query(r.Context(), req.Question, req.TopK)
	if err != nil {
		writeError(w, http.StatusBadGateway, "failed to answer query: "+err.Error())
		return
	}
	if ans.Sources == nil {
		ans.Sources = []rag.Source{}
	}
	writeJSON(w, http.StatusOK, ans)
}

// ---- helpers ----

// cors applies a minimal CORS policy. The allowed origin is configurable so a
// production deployment can pin it to the deployed frontend.
func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := s.corsOrigin
		if origin == "" {
			origin = "*"
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Vary", "Origin")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// decodeJSON strictly decodes a JSON body, enforcing the size cap and
// rejecting unknown fields. It writes the error response itself and returns
// false on failure so handlers can early-return.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return false
		}
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

// newID returns a short random hex id for a document.
func newID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand failing is catastrophic and unrecoverable; fall back to
		// a timestamp so we never return an empty id.
		return "doc-" + time.Now().UTC().Format("20060102150405.000000")
	}
	return "doc-" + hex.EncodeToString(b[:])
}
