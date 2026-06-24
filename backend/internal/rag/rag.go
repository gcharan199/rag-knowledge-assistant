package rag

import (
	"context"
	"fmt"
	"strings"

	"github.com/gcharan199/rag-knowledge-assistant/internal/gemini"
	"github.com/gcharan199/rag-knowledge-assistant/internal/store"
)

// AbstainAnswer is the exact, user-facing string returned whenever the system
// declines to answer. It is a constant so the eval suite and the frontend can
// detect abstention reliably rather than pattern-matching prose.
const AbstainAnswer = "I don't know based on the provided documents."

// Source is a citation: the chunk an answer drew on, with enough metadata for
// the UI to render a chip and snippet and for the eval to verify grounding.
type Source struct {
	DocTitle   string  `json:"docTitle"`
	ChunkIndex int     `json:"chunkIndex"`
	Snippet    string  `json:"snippet"`
	Score      float64 `json:"score"`
}

// Answer is the full result of a query.
type Answer struct {
	Answer    string   `json:"answer"`
	Sources   []Source `json:"sources"`
	Abstained bool     `json:"abstained"`
}

// Engine ties retrieval, generation, and the abstention guardrail together.
// It depends only on the gemini.Client interface and the VectorStore
// interface, so it is fully testable with fakes.
type Engine struct {
	Store     store.VectorStore
	LLM       gemini.Client
	Threshold float64 // minimum top-1 cosine similarity to attempt an answer
	DefaultK  int
}

// snippetLen bounds the length of a citation snippet shown in the UI.
const snippetLen = 240

// systemInstruction constrains the model to the supplied context and gives it
// an explicit, machine-detectable way to abstain. This is the first line of
// the anti-hallucination defence; the similarity threshold is the second.
const systemInstruction = `You are a careful question-answering assistant for a document knowledge base.
Rules:
- Answer ONLY using the numbered CONTEXT passages provided. Do not use outside knowledge.
- Cite every claim with bracketed source numbers like [1] or [2], matching the passage numbers.
- If the context does not contain enough information to answer, reply with EXACTLY this sentence and nothing else: "I don't know based on the provided documents."
- Be concise and factual. Never invent citations or facts that are not in the context.`

// Ingest chunks a document, embeds the chunks, and stores them. It returns the
// number of chunks created. The DocID is the caller's responsibility so it can
// be surfaced to the client and used for de-duplication later.
func (e *Engine) Ingest(ctx context.Context, docID, title, text string, chunkSize, overlap int) (int, error) {
	texts := Chunk(text, chunkSize, overlap)
	if len(texts) == 0 {
		return 0, fmt.Errorf("rag: document %q produced no chunks", title)
	}

	embeddings, err := e.LLM.Embed(ctx, texts, true /* docMode */)
	if err != nil {
		return 0, err
	}
	if len(embeddings) != len(texts) {
		return 0, fmt.Errorf("rag: embedding count %d != chunk count %d", len(embeddings), len(texts))
	}

	chunks := make([]store.Chunk, len(texts))
	for i := range texts {
		chunks[i] = store.Chunk{
			ID:         fmt.Sprintf("%s#%d", docID, i),
			DocID:      docID,
			DocTitle:   title,
			ChunkIndex: i,
			Text:       texts[i],
			Embedding:  embeddings[i],
		}
	}
	if err := e.Store.Add(ctx, chunks); err != nil {
		return 0, err
	}
	return len(chunks), nil
}

// Query runs the full RAG pipeline: embed the question, retrieve the top-k
// chunks, apply the abstention guardrail, and (only if we cleared the bar)
// call the model to generate a grounded, cited answer.
func (e *Engine) Query(ctx context.Context, question string, topK int) (Answer, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return Answer{}, fmt.Errorf("rag: empty question")
	}
	if topK <= 0 {
		topK = e.DefaultK
	}
	if topK <= 0 {
		topK = 4
	}

	qEmb, err := e.LLM.Embed(ctx, []string{question}, false /* query mode */)
	if err != nil {
		return Answer{}, err
	}
	if len(qEmb) != 1 {
		return Answer{}, fmt.Errorf("rag: expected 1 query embedding, got %d", len(qEmb))
	}

	hits, err := e.Store.Search(ctx, qEmb[0], topK)
	if err != nil {
		return Answer{}, err
	}

	// Guardrail 1 (retrieval-side): if nothing was retrieved, or the best
	// match is below threshold, abstain WITHOUT calling generation. This is
	// the cheap, deterministic hallucination guard — no tokens spent, no
	// chance for the model to confabulate.
	if ShouldAbstain(hits, e.Threshold) {
		return Answer{
			Answer:    AbstainAnswer,
			Sources:   nil,
			Abstained: true,
		}, nil
	}

	prompt := BuildPrompt(question, hits)
	raw, err := e.LLM.Generate(ctx, systemInstruction, prompt)
	if err != nil {
		return Answer{}, err
	}
	answer := strings.TrimSpace(raw)

	// Guardrail 2 (generation-side): the model may itself decide the context
	// is insufficient and emit the abstention sentence. Honour that.
	if IsAbstention(answer) {
		return Answer{Answer: AbstainAnswer, Sources: nil, Abstained: true}, nil
	}

	return Answer{
		Answer:    answer,
		Sources:   toSources(hits),
		Abstained: false,
	}, nil
}

// ShouldAbstain reports whether retrieval was too weak to attempt an answer.
// The decision keys off the single best similarity: if even the closest chunk
// is below threshold, the corpus almost certainly does not cover the question.
func ShouldAbstain(hits []store.Scored, threshold float64) bool {
	if len(hits) == 0 {
		return true
	}
	return hits[0].Score < threshold
}

// IsAbstention reports whether a generated answer is the model abstaining.
// It tolerates minor punctuation/whitespace drift around the canonical phrase
// so we don't accidentally treat a genuine abstention as a real answer.
func IsAbstention(answer string) bool {
	norm := strings.ToLower(strings.TrimSpace(answer))
	norm = strings.Trim(norm, " .\"'")
	target := strings.Trim(strings.ToLower(AbstainAnswer), " .\"'")
	return norm == target || strings.Contains(norm, "i don't know based on the provided documents")
}

// BuildPrompt assembles the numbered-context prompt sent to the model. Passage
// numbers are 1-based to match the citation style requested in the system
// instruction and rendered by the UI.
func BuildPrompt(question string, hits []store.Scored) string {
	var b strings.Builder
	b.WriteString("CONTEXT:\n")
	for i, h := range hits {
		fmt.Fprintf(&b, "[%d] (source: %q)\n%s\n\n", i+1, h.Chunk.DocTitle, strings.TrimSpace(h.Chunk.Text))
	}
	b.WriteString("QUESTION:\n")
	b.WriteString(question)
	b.WriteString("\n\nAnswer using only the context above, citing passages by their bracketed numbers. ")
	b.WriteString("If the context is insufficient, reply exactly: \"")
	b.WriteString(AbstainAnswer)
	b.WriteString("\"")
	return b.String()
}

func toSources(hits []store.Scored) []Source {
	sources := make([]Source, len(hits))
	for i, h := range hits {
		sources[i] = Source{
			DocTitle:   h.Chunk.DocTitle,
			ChunkIndex: h.Chunk.ChunkIndex,
			Snippet:    snippet(h.Chunk.Text),
			Score:      h.Score,
		}
	}
	return sources
}

func snippet(text string) string {
	text = strings.TrimSpace(strings.Join(strings.Fields(text), " "))
	if len(text) <= snippetLen {
		return text
	}
	// Trim to the last word boundary within the limit so snippets read cleanly.
	cut := snippetLen
	for cut > 0 && text[cut] != ' ' {
		cut--
	}
	if cut == 0 {
		cut = snippetLen
	}
	return strings.TrimSpace(text[:cut]) + "…"
}
