package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gcharan199/rag-knowledge-assistant/internal/gemini"
	"github.com/gcharan199/rag-knowledge-assistant/internal/rag"
	"github.com/gcharan199/rag-knowledge-assistant/internal/store"
)

// newTestServer builds a fully-wired Server backed by the fake LLM so handler
// tests run with no API key and deterministic behaviour.
func newTestServer(t *testing.T, threshold float64, gen *gemini.FakeClient) http.Handler {
	t.Helper()
	st, err := store.NewMemoryStore(nil)
	if err != nil {
		t.Fatal(err)
	}
	engine := &rag.Engine{Store: st, LLM: gen, Threshold: threshold, DefaultK: 3}
	srv := NewServer(Options{
		Engine:     engine,
		Store:      st,
		ChunkSize:  200,
		Overlap:    40,
		CORSOrigin: "*",
	})
	return srv.Router()
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	h := newTestServer(t, 0.5, gemini.NewFake(64))
	rec := do(t, h, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp healthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Status != "ok" {
		t.Fatalf("unexpected status: %+v", resp)
	}
}

func TestIngestHappyPath(t *testing.T) {
	h := newTestServer(t, 0.5, gemini.NewFake(64))
	rec := do(t, h, http.MethodPost, "/api/ingest",
		`{"title":"Geo","text":"The capital of France is Paris. It sits on the Seine."}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp ingestResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.ChunkCount < 1 || resp.DocID == "" {
		t.Fatalf("unexpected ingest response: %+v", resp)
	}
}

func TestIngestValidation(t *testing.T) {
	h := newTestServer(t, 0.5, gemini.NewFake(64))
	cases := []struct {
		name, body string
		want       int
	}{
		{"missing title", `{"text":"hello"}`, http.StatusBadRequest},
		{"missing text", `{"title":"X"}`, http.StatusBadRequest},
		{"blank fields", `{"title":"  ","text":"  "}`, http.StatusBadRequest},
		{"bad json", `{"title":`, http.StatusBadRequest},
		{"unknown field", `{"title":"X","text":"y","z":1}`, http.StatusBadRequest},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := do(t, h, http.MethodPost, "/api/ingest", c.body)
			if rec.Code != c.want {
				t.Fatalf("status=%d want %d body=%s", rec.Code, c.want, rec.Body.String())
			}
		})
	}
}

func TestQueryOnEmptyCorpusAbstains(t *testing.T) {
	h := newTestServer(t, 0.5, gemini.NewFake(64))
	rec := do(t, h, http.MethodPost, "/api/query", `{"question":"anything?"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp rag.Answer
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.Abstained || resp.Answer != rag.AbstainAnswer {
		t.Fatalf("empty corpus must abstain, got %+v", resp)
	}
	if resp.Sources == nil {
		t.Fatal("sources must be [] not null for JSON consumers")
	}
}

func TestIngestThenQueryGroundedHandler(t *testing.T) {
	fake := gemini.NewFake(64)
	fake.GenerateFunc = func(_ context.Context, _, prompt string) (string, error) {
		if strings.Contains(prompt, "Paris") {
			return "The capital of France is Paris [1].", nil
		}
		return rag.AbstainAnswer, nil
	}
	h := newTestServer(t, 0.15, fake)

	if rec := do(t, h, http.MethodPost, "/api/ingest",
		`{"title":"Geo","text":"The capital of France is Paris. Paris is on the Seine river."}`); rec.Code != http.StatusCreated {
		t.Fatalf("ingest failed: %d %s", rec.Code, rec.Body.String())
	}

	rec := do(t, h, http.MethodPost, "/api/query", `{"question":"What is the capital of France?","topK":3}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp rag.Answer
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Abstained {
		t.Fatalf("expected grounded answer, got abstention: %+v", resp)
	}
	if len(resp.Sources) == 0 || !strings.Contains(resp.Answer, "[1]") {
		t.Fatalf("expected cited answer with sources: %+v", resp)
	}
}

func TestQueryValidation(t *testing.T) {
	h := newTestServer(t, 0.5, gemini.NewFake(64))
	// empty question
	if rec := do(t, h, http.MethodPost, "/api/query", `{"question":"  "}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("blank question want 400, got %d", rec.Code)
	}
	// topK out of range
	if rec := do(t, h, http.MethodPost, "/api/query", `{"question":"x","topK":99}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("topK=99 want 400, got %d", rec.Code)
	}
}

func TestDocumentsEndpoint(t *testing.T) {
	h := newTestServer(t, 0.5, gemini.NewFake(64))
	_ = do(t, h, http.MethodPost, "/api/ingest", `{"title":"Doc","text":"some content to embed here."}`)
	rec := do(t, h, http.MethodGet, "/api/documents", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	var resp documentsResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if len(resp.Documents) != 1 || resp.Documents[0].Title != "Doc" {
		t.Fatalf("unexpected documents: %+v", resp.Documents)
	}
}

func TestCORSPreflight(t *testing.T) {
	h := newTestServer(t, 0.5, gemini.NewFake(64))
	req := httptest.NewRequest(http.MethodOptions, "/api/query", bytes.NewReader(nil))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight want 204, got %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Fatal("missing CORS origin header")
	}
}
