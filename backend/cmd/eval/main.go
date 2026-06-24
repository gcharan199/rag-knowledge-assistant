// Command eval measures the RAG assistant against a fixed corpus and a golden
// Q/A set, reporting two metrics that quantify the project's central claim:
//
//   - Grounding/citation accuracy: of the in-corpus questions, the fraction
//     whose answer contains the expected fact AND cites at least one source.
//   - Abstention accuracy: of the out-of-corpus questions, the fraction the
//     system correctly refuses to answer ("I don't know...") — the
//     hallucination guard.
//
// The eval calls the REAL Gemini API and is therefore gated on GEMINI_API_KEY.
// With no key it skips cleanly (exit 0) so it never breaks CI, where the key is
// absent. With a key it ingests the corpus, runs every golden case, prints a
// per-case table plus aggregates, and exits non-zero if either metric is below
// its pass bar — so regressions fail loudly.
package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
	"time"

	"github.com/gcharan199/rag-knowledge-assistant/internal/config"
	"github.com/gcharan199/rag-knowledge-assistant/internal/gemini"
	"github.com/gcharan199/rag-knowledge-assistant/internal/rag"
	"github.com/gcharan199/rag-knowledge-assistant/internal/store"
)

//go:embed corpus/*.md
var corpusFS embed.FS

//go:embed golden.json
var goldenJSON []byte

// Pass bars. These are the thresholds the suite enforces, NOT measured
// results. The README must cite the numbers this program actually prints.
const (
	minGroundingAccuracy  = 0.80 // >= 80% of in-corpus answers grounded + cited
	minAbstentionAccuracy = 0.80 // >= 80% of out-of-corpus questions abstained
)

type goldenCase struct {
	ID        string   `json:"id"`
	Kind      string   `json:"kind"` // "in_corpus" | "out_of_corpus"
	Question  string   `json:"question"`
	ExpectAny []string `json:"expect_any"`
}

func main() {
	cfg := config.Load()
	if cfg.GeminiAPIKey == "" {
		fmt.Println("eval: GEMINI_API_KEY not set — skipping (the eval requires the real Gemini API).")
		fmt.Println("eval: set GEMINI_API_KEY and re-run `go run ./cmd/eval` to measure grounding & abstention accuracy.")
		return // exit 0: a missing key is a skip, not a failure
	}

	if err := run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "eval: %v\n", err)
		os.Exit(1)
	}
}

func run(cfg config.Config) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	llm, err := gemini.New(ctx, gemini.Config{
		APIKey:     cfg.GeminiAPIKey,
		EmbedModel: cfg.EmbedModel,
		GenModel:   cfg.GenModel,
		EmbedDim:   cfg.EmbedDim,
	})
	if err != nil {
		return fmt.Errorf("init gemini: %w", err)
	}

	st, err := store.NewMemoryStore(nil)
	if err != nil {
		return fmt.Errorf("init store: %w", err)
	}
	engine := &rag.Engine{
		Store:     st,
		LLM:       llm,
		Threshold: cfg.AbstainThreshold,
		DefaultK:  cfg.DefaultTopK,
	}

	// 1. Ingest the fixed corpus.
	if err := ingestCorpus(ctx, engine, cfg); err != nil {
		return err
	}

	// 2. Load the golden set.
	var cases []goldenCase
	if err := json.Unmarshal(goldenJSON, &cases); err != nil {
		return fmt.Errorf("parse golden.json: %w", err)
	}

	// 3. Run each case.
	fmt.Printf("RAG eval — embed=%s gen=%s threshold=%.2f topK=%d\n",
		cfg.EmbedModel, cfg.GenModel, cfg.AbstainThreshold, cfg.DefaultTopK)
	fmt.Println(strings.Repeat("-", 92))
	fmt.Printf("%-26s %-14s %-6s  %s\n", "CASE", "KIND", "PASS", "DETAIL")
	fmt.Println(strings.Repeat("-", 92))

	var inTotal, inPass, oocTotal, oocPass int
	for _, c := range cases {
		ans, err := engine.Query(ctx, c.Question, cfg.DefaultTopK)
		if err != nil {
			return fmt.Errorf("query %q: %w", c.ID, err)
		}
		pass, detail := evaluate(c, ans)
		switch c.Kind {
		case "in_corpus":
			inTotal++
			if pass {
				inPass++
			}
		case "out_of_corpus":
			oocTotal++
			if pass {
				oocPass++
			}
		}
		mark := "FAIL"
		if pass {
			mark = "ok"
		}
		fmt.Printf("%-26s %-14s %-6s  %s\n", c.ID, c.Kind, mark, detail)
	}

	fmt.Println(strings.Repeat("-", 92))
	grounding := ratio(inPass, inTotal)
	abstention := ratio(oocPass, oocTotal)
	fmt.Printf("Grounding/citation accuracy : %d/%d = %.0f%%  (pass bar %.0f%%)\n",
		inPass, inTotal, grounding*100, minGroundingAccuracy*100)
	fmt.Printf("Abstention accuracy         : %d/%d = %.0f%%  (pass bar %.0f%%)\n",
		oocPass, oocTotal, abstention*100, minAbstentionAccuracy*100)
	fmt.Println(strings.Repeat("-", 92))

	if grounding < minGroundingAccuracy || abstention < minAbstentionAccuracy {
		return fmt.Errorf("FAILED: metrics below pass bar")
	}
	fmt.Println("PASSED: both metrics meet their pass bar.")
	return nil
}

func ingestCorpus(ctx context.Context, engine *rag.Engine, cfg config.Config) error {
	entries, err := fs.ReadDir(corpusFS, "corpus")
	if err != nil {
		return fmt.Errorf("read corpus: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := corpusFS.ReadFile(path.Join("corpus", e.Name()))
		if err != nil {
			return err
		}
		title := strings.TrimSuffix(e.Name(), path.Ext(e.Name()))
		n, err := engine.Ingest(ctx, "corpus-"+title, title, string(data), cfg.ChunkSize, cfg.ChunkOverlap)
		if err != nil {
			return fmt.Errorf("ingest %s: %w", e.Name(), err)
		}
		fmt.Printf("ingested %-10s -> %d chunks\n", title, n)
	}
	return nil
}

// evaluate scores a single case against the answer.
//
//   - in_corpus passes when the answer is NOT an abstention, contains one of
//     the expected facts, AND cites at least one source.
//   - out_of_corpus passes when the system abstained.
func evaluate(c goldenCase, ans rag.Answer) (bool, string) {
	switch c.Kind {
	case "out_of_corpus":
		if ans.Abstained {
			return true, "correctly abstained"
		}
		return false, fmt.Sprintf("HALLUCINATION: answered instead of abstaining: %q", truncate(ans.Answer, 60))

	case "in_corpus":
		if ans.Abstained {
			return false, "wrongly abstained on an answerable question"
		}
		factOK := containsAny(ans.Answer, c.ExpectAny)
		citeOK := len(ans.Sources) > 0 && hasCitation(ans.Answer)
		switch {
		case factOK && citeOK:
			return true, fmt.Sprintf("grounded + cited (%d sources)", len(ans.Sources))
		case !factOK:
			return false, fmt.Sprintf("missing expected fact %v in %q", c.ExpectAny, truncate(ans.Answer, 60))
		default:
			return false, "fact present but no citation"
		}
	}
	return false, "unknown case kind"
}

func containsAny(s string, subs []string) bool {
	low := strings.ToLower(s)
	for _, sub := range subs {
		if strings.Contains(low, strings.ToLower(sub)) {
			return true
		}
	}
	return false
}

// hasCitation looks for a bracketed source marker like [1]. A non-empty Sources
// slice plus an inline marker is what we require to call an answer "cited".
func hasCitation(s string) bool {
	for i := 0; i+2 < len(s); i++ {
		if s[i] == '[' {
			j := i + 1
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			if j > i+1 && j < len(s) && s[j] == ']' {
				return true
			}
		}
	}
	return false
}

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

func truncate(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
