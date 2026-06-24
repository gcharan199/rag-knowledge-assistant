package rag

import (
	"context"
	"strings"
	"testing"

	"github.com/gcharan199/rag-knowledge-assistant/internal/gemini"
	"github.com/gcharan199/rag-knowledge-assistant/internal/store"
)

func TestShouldAbstain(t *testing.T) {
	tests := []struct {
		name      string
		hits      []store.Scored
		threshold float64
		want      bool
	}{
		{"no hits", nil, 0.5, true},
		{"top below threshold", []store.Scored{{Score: 0.4}}, 0.5, true},
		{"top at threshold", []store.Scored{{Score: 0.5}}, 0.5, false},
		{"top above threshold", []store.Scored{{Score: 0.9}, {Score: 0.1}}, 0.5, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ShouldAbstain(tt.hits, tt.threshold); got != tt.want {
				t.Fatalf("ShouldAbstain=%v want %v", got, tt.want)
			}
		})
	}
}

func TestIsAbstention(t *testing.T) {
	yes := []string{
		AbstainAnswer,
		"I don't know based on the provided documents",
		"  I don't know based on the provided documents.  ",
		"\"I don't know based on the provided documents.\"",
	}
	for _, s := range yes {
		if !IsAbstention(s) {
			t.Fatalf("expected abstention for %q", s)
		}
	}
	no := []string{
		"The capital of France is Paris [1].",
		"I think the answer is 42.",
		"",
	}
	for _, s := range no {
		if IsAbstention(s) {
			t.Fatalf("did not expect abstention for %q", s)
		}
	}
}

func TestBuildPromptNumbersAndQuestion(t *testing.T) {
	hits := []store.Scored{
		{Chunk: store.Chunk{DocTitle: "Doc A", Text: "Fact one."}},
		{Chunk: store.Chunk{DocTitle: "Doc B", Text: "Fact two."}},
	}
	p := BuildPrompt("What is the fact?", hits)
	if !strings.Contains(p, "[1]") || !strings.Contains(p, "[2]") {
		t.Fatalf("prompt missing numbered passages: %s", p)
	}
	if !strings.Contains(p, "What is the fact?") {
		t.Fatalf("prompt missing question: %s", p)
	}
	if !strings.Contains(p, AbstainAnswer) {
		t.Fatalf("prompt missing abstention instruction: %s", p)
	}
}

// newTestEngine wires the engine with a fake LLM and an in-memory store.
func newTestEngine(t *testing.T, threshold float64, gen *gemini.FakeClient) *Engine {
	t.Helper()
	s, err := store.NewMemoryStore(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &Engine{Store: s, LLM: gen, Threshold: threshold, DefaultK: 3}
}

func TestIngestThenQueryGrounded(t *testing.T) {
	fake := gemini.NewFake(64)
	// Generation echoes a grounded, cited answer.
	fake.GenerateFunc = func(_ context.Context, _, prompt string) (string, error) {
		if !strings.Contains(prompt, "photosynthesis") {
			return AbstainAnswer, nil
		}
		return "Plants make energy via photosynthesis [1].", nil
	}
	e := newTestEngine(t, 0.2, fake)
	ctx := context.Background()

	_, err := e.Ingest(ctx, "doc1", "Biology", "Photosynthesis lets plants convert sunlight into chemical energy. Chlorophyll absorbs light.", 200, 40)
	if err != nil {
		t.Fatal(err)
	}

	ans, err := e.Query(ctx, "How do plants get energy from photosynthesis?", 3)
	if err != nil {
		t.Fatal(err)
	}
	if ans.Abstained {
		t.Fatalf("expected grounded answer, got abstention")
	}
	if len(ans.Sources) == 0 {
		t.Fatalf("expected at least one source")
	}
	if !strings.Contains(ans.Answer, "[1]") {
		t.Fatalf("expected citation in answer: %q", ans.Answer)
	}
}

// TestQueryAbstainsBelowThreshold is the central anti-hallucination test:
// an out-of-corpus question whose best similarity is below threshold must
// abstain WITHOUT invoking generation at all.
func TestQueryAbstainsBelowThreshold(t *testing.T) {
	generated := false
	fake := gemini.NewFake(64)
	fake.GenerateFunc = func(_ context.Context, _, _ string) (string, error) {
		generated = true
		return "I should not have been called.", nil
	}
	// Threshold of 0.99 is effectively unreachable for unrelated text.
	e := newTestEngine(t, 0.99, fake)
	ctx := context.Background()

	_, err := e.Ingest(ctx, "doc1", "Cooking", "Boil pasta in salted water for eight minutes.", 200, 40)
	if err != nil {
		t.Fatal(err)
	}

	ans, err := e.Query(ctx, "What is the orbital period of Jupiter?", 3)
	if err != nil {
		t.Fatal(err)
	}
	if !ans.Abstained {
		t.Fatalf("expected abstention for out-of-corpus question")
	}
	if ans.Answer != AbstainAnswer {
		t.Fatalf("expected exact abstain answer, got %q", ans.Answer)
	}
	if len(ans.Sources) != 0 {
		t.Fatalf("abstention must carry no sources, got %d", len(ans.Sources))
	}
	if generated {
		t.Fatalf("generation must NOT be called when retrieval is below threshold")
	}
}

// TestQueryHonoursModelAbstention covers guardrail 2: retrieval clears the bar
// but the model itself decides it cannot answer.
func TestQueryHonoursModelAbstention(t *testing.T) {
	fake := gemini.NewFake(64)
	fake.GenerateFunc = func(_ context.Context, _, _ string) (string, error) {
		return AbstainAnswer, nil
	}
	e := newTestEngine(t, 0.0, fake) // threshold 0 => always reaches generation
	ctx := context.Background()
	_, _ = e.Ingest(ctx, "doc1", "Doc", "Some unrelated content about gardening tools.", 200, 40)

	ans, err := e.Query(ctx, "anything", 3)
	if err != nil {
		t.Fatal(err)
	}
	if !ans.Abstained || ans.Answer != AbstainAnswer {
		t.Fatalf("expected model abstention to be honoured, got %+v", ans)
	}
}

func TestQueryEmptyQuestion(t *testing.T) {
	e := newTestEngine(t, 0.5, gemini.NewFake(64))
	if _, err := e.Query(context.Background(), "   ", 3); err == nil {
		t.Fatal("expected error for empty question")
	}
}

func TestIngestEmptyText(t *testing.T) {
	e := newTestEngine(t, 0.5, gemini.NewFake(64))
	if _, err := e.Ingest(context.Background(), "d", "Title", "   ", 200, 40); err == nil {
		t.Fatal("expected error ingesting empty text")
	}
}
