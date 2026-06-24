# RAG Knowledge Assistant

> Grounded document Q&A with citations and an honest **"I don't know"** guardrail.
> Ask questions over your own documents; every answer is backed by retrieved
> passages, cites its sources, and **abstains** rather than hallucinate when the
> corpus can't support an answer.

<p>
  <img alt="Go" src="https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white">
  <img alt="Next.js" src="https://img.shields.io/badge/Next.js-15-000000?logo=next.js&logoColor=white">
  <img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-strict-3178C6?logo=typescript&logoColor=white">
  <img alt="Gemini" src="https://img.shields.io/badge/Gemini-embeddings%20%2B%20flash-8E75B2?logo=googlegemini&logoColor=white">
  <img alt="License" src="https://img.shields.io/badge/license-MIT-green">
</p>

---

## The pitch

Most "chat with your docs" demos will happily make something up when they can't
find an answer. That's the failure mode that matters in a real knowledge tool —
a confident wrong answer is worse than no answer.

This project is built around the opposite default: **it would rather say "I don't
know" than guess.** It does retrieval-augmented generation (RAG) with two
explicit anti-hallucination guardrails, renders **inline citations** that link to
the exact passages used, and ships a **measured evaluation suite** that quantifies
both how well it grounds answers and how reliably it abstains.

The interesting engineering is not "call an LLM" — it's the **abstention rule**,
the **mockable LLM seam** that makes the whole thing testable without an API key,
and the **eval harness** that turns "it works" into a number.

---

## Screenshot

> _Placeholder._ To capture: run the backend and frontend locally (see
> [Setup](#setup)), open <http://localhost:3000>, click **Load demo corpus**, and
> screenshot two states:
>
> 1. A **grounded answer** — e.g. _"Why is Mars called the Red Planet?"_ — showing
>    inline citation chips and the linked sources panel with similarity meters.
> 2. An **abstention** — e.g. _"What is the capital of France?"_ — showing the
>    calm "Abstained — no hallucination" state.
>
> Save them to `docs/screenshot-grounded.png` and `docs/screenshot-abstain.png`
> and embed here. (No fabricated screenshot is committed.)

---

## How it works

```mermaid
flowchart LR
    subgraph Ingest["Ingest pipeline"]
        A[Document<br/>paste or .txt/.md] --> B[Chunk<br/>overlapping windows]
        B --> C[Embed<br/>gemini-embedding-001<br/>RETRIEVAL_DOCUMENT]
        C --> D[(Vector store<br/>in-memory + cosine)]
    end

    subgraph Query["Query pipeline"]
        Q[Question] --> E[Embed query<br/>RETRIEVAL_QUERY]
        E --> F[Retrieve top-k<br/>cosine similarity]
        F --> G{Top-1 score<br/>≥ threshold?}
        G -- no --> H["Abstain<br/>I don't know based<br/>on the provided documents"]
        G -- yes --> I[Assemble prompt<br/>numbered context]
        I --> J[Generate<br/>gemini-2.5-flash<br/>cite sources]
        J --> K{Model emitted<br/>abstention?}
        K -- yes --> H
        K -- no --> L[Grounded answer<br/>+ citations + sources]
    end

    D -.-> F
```

The two diamonds are the anti-hallucination guard. See
[Abstention design](#abstention--anti-hallucination-design).

---

## Features

- **Ingest** documents by pasting text or uploading `.txt` / `.md`.
- **Chunking** with character-based overlapping windows that prefer paragraph and
  word boundaries, so a fact spanning a boundary isn't lost.
- **Retrieval** via exact brute-force cosine similarity over a clean
  `VectorStore` interface (in-memory implementation, optional JSON persistence).
- **Asymmetric embeddings** — documents and queries are embedded with the
  matching Gemini task type (`RETRIEVAL_DOCUMENT` vs `RETRIEVAL_QUERY`).
- **Grounded generation** that cites passages inline (`[1]`, `[2]`) and is held to
  the supplied context by a strict system instruction at low temperature.
- **Two-stage abstention** guardrail (retrieval-side _and_ generation-side).
- **Inline citation chips** in the UI that scroll to and highlight the cited
  source, each shown with its snippet and a similarity meter.
- **A distinct, calm "abstained" UI state** that makes the honesty visible.
- **Deterministic unit tests** that run with no API key via a faked LLM seam.
- **A real eval suite** that measures grounding/citation accuracy and abstention
  accuracy against a fixed corpus and golden Q/A set.

---

## Why Go here?

- **A typed, mockable seam at the only I/O boundary.** The entire LLM dependency
  lives behind a two-method interface (`Embed`, `Generate`). Go interfaces make
  that seam trivial to fake, so the whole pipeline — chunking, retrieval,
  abstention, HTTP handlers — is unit-tested deterministically with **no API key
  and no network**. That's the property that makes the test suite CI-friendly.
- **Pure functions for the logic that matters.** Chunking and the abstention rule
  are pure and side-effect-free, so the project's central correctness claim is
  verifiable in isolation.
- **A single, small, static binary.** No cgo, no runtime, no interpreter — the
  backend builds into a ~15 MB static binary that drops into a distroless image
  and starts instantly. Ideal for Fly.io / Render and cheap to run.
- **Concurrency for free.** The in-memory store is a `sync.RWMutex`-guarded slice;
  the server handles concurrent ingests and queries safely, verified under
  `go test -race`.

---

## Abstention / anti-hallucination design

The system refuses to answer unless it has evidence. Two independent guardrails:

**1. Retrieval-side (cheap, deterministic).**
After embedding the question and retrieving the top-_k_ chunks, the engine looks
at the **single best cosine similarity**. If even the closest chunk scores below
`RAG_ABSTAIN_THRESHOLD` (default `0.55`), the corpus almost certainly doesn't
cover the question — so the system returns the exact sentence
`"I don't know based on the provided documents."` **without calling generation at
all.** No tokens spent, no opportunity for the model to confabulate.

**2. Generation-side (belt and braces).**
If retrieval clears the bar, the prompt is assembled from numbered context
passages and the model is given a strict system instruction: answer _only_ from
the context, cite every claim, and — if the context is insufficient — reply with
exactly the abstention sentence. The engine detects that sentence and surfaces it
as an abstention rather than a normal answer.

This split matters: guardrail 1 catches "nothing relevant was retrieved";
guardrail 2 catches "relevant-ish passages were retrieved but they still don't
actually answer the question." A single threshold can't catch both.

The abstention string is a **constant** shared by the backend, the eval, and the
frontend, so detection is exact rather than fuzzy prose-matching.

---

## Evaluation methodology

The differentiator. "It works" is replaced with two measured numbers.

`cmd/eval` ([backend/cmd/eval/main.go](backend/cmd/eval/main.go)) ingests a
**fixed corpus** (real fixture files under `backend/cmd/eval/corpus/` — solar
system, HTTP status codes, coffee) and runs a **golden Q/A set**
([backend/cmd/eval/golden.json](backend/cmd/eval/golden.json)) of two kinds of
question:

- **in-corpus** — has an expected fact the answer must contain, _and_ the answer
  must cite ≥ 1 source.
- **out-of-corpus** — has no supporting passage; the system **must abstain**.

It reports two metrics, prints a per-case table, and **exits non-zero** if either
metric falls below its pass bar (80%), so regressions fail loudly:

| Metric | Definition |
| --- | --- |
| **Grounding / citation accuracy** | % of in-corpus questions whose answer contains the expected fact **and** cites at least one source. |
| **Abstention accuracy** | % of out-of-corpus questions correctly answered _"I don't know…"_ (the hallucination guard). |

**Corpus / golden-set size:** 3 documents; 11 golden cases (7 in-corpus, 4
out-of-corpus).

> **Honest disclosure:** this README does **not** print fabricated metric numbers.
> The eval calls the live Gemini API, so the exact percentages depend on your run.
> Run it yourself (below) and paste the printed aggregate here. The harness is
> designed so the numbers are reproducible and the pass bars are enforced in code.

**Run the eval** (requires a Gemini key; skips cleanly with exit 0 if absent —
which is why it is _not_ in CI):

```bash
cd backend
export GEMINI_API_KEY=your_key_here
go run ./cmd/eval
```

Example shape of the output (illustrative format, not measured values):

```
RAG eval — embed=gemini-embedding-001 gen=gemini-2.5-flash threshold=0.55 topK=4
--------------------------------------------------------------------------------
CASE                       KIND           PASS    DETAIL
--------------------------------------------------------------------------------
solar-largest-planet       in_corpus      ok      grounded + cited (4 sources)
ooc-capital-france         out_of_corpus  ok      correctly abstained
...
--------------------------------------------------------------------------------
Grounding/citation accuracy : 7/7  = 100%  (pass bar 80%)
Abstention accuracy         : 4/4  = 100%  (pass bar 80%)
```

---

## Architecture

```
rag-knowledge-assistant/
├── backend/                      # Go 1.24, chi router
│   ├── cmd/
│   │   ├── server/main.go        # wiring + graceful shutdown
│   │   └── eval/                 # accuracy eval (corpus/ + golden.json)
│   └── internal/
│       ├── api/                  # chi handlers: /ingest /query /documents /health
│       ├── rag/                  # chunking, retrieval, prompt, abstention (pure)
│       ├── gemini/               # ONLY package importing the genai SDK + the fake
│       ├── store/                # VectorStore interface + in-memory cosine impl
│       └── config/               # env config
└── frontend/                     # Next.js 15 App Router, TS strict, Tailwind
    └── src/
        ├── app/                  # layout + page (research-console UI)
        ├── components/           # DocumentPanel, QueryConsole, AnswerView, …
        └── lib/                  # typed API client, citation parser, types
```

**Dependency direction:** `api` and `rag` depend on the **interfaces**
(`gemini.Client`, `store.VectorStore`), never on concrete implementations. The
real Gemini client and the fake both satisfy `gemini.Client`; the in-memory store
and any future Qdrant/pgvector backend both satisfy `store.VectorStore`.

### API

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| `GET` | `/api/health` | — | `{ status, chunks, docs }` |
| `GET` | `/api/documents` | — | `{ documents: [{ id, title, chunkCount }] }` |
| `POST` | `/api/ingest` | `{ title, text }` | `{ docId, title, chunkCount }` |
| `POST` | `/api/query` | `{ question, topK? }` | `{ answer, sources: [{ docTitle, chunkIndex, snippet, score }], abstained }` |

---

## Setup

### Prerequisites

- **Go 1.24+** (required by the `google.golang.org/genai` SDK)
- **Node 20+** and **pnpm** (npm works too)
- A **free Gemini API key** — create one at
  <https://aistudio.google.com/app/apikey>. (Optional for local UI work: without
  it the backend boots with a deterministic fake LLM, so retrieval works but
  answers are canned.)

### Backend

```bash
cd backend
cp .env.example .env          # then set GEMINI_API_KEY in .env (or export it)
export GEMINI_API_KEY=your_key_here

go vet ./...                  # static checks
go test ./...                 # unit tests (no key needed — faked LLM seam)
go run ./cmd/server           # serves on :8080
```

### Frontend

```bash
cd frontend
cp .env.example .env.local    # NEXT_PUBLIC_API_BASE_URL=http://localhost:8080
pnpm install
pnpm dev                      # http://localhost:3000
```

Open <http://localhost:3000>, click **Load demo corpus**, and try the suggested
questions — including an out-of-corpus one to watch it abstain.

---

## Deploy

### Backend → Fly.io or Render (Docker)

The backend ships a multi-stage `Dockerfile` producing a static binary on a
distroless base.

**Fly.io**

```bash
cd backend
fly launch --no-deploy            # generates fly.toml; choose a region
fly secrets set GEMINI_API_KEY=your_key_here
fly deploy
```

**Render** — create a **Web Service** from the repo, root directory `backend`,
environment **Docker**. Add an env var `GEMINI_API_KEY`. Render injects `PORT`;
the server already reads it.

Set `CORS_ALLOWED_ORIGIN` to your deployed frontend origin in production.

### Frontend → Vercel

Import the repo, set the project root to `frontend`, and add an environment
variable:

```
NEXT_PUBLIC_API_BASE_URL = https://your-backend-host
```

Deploy. The static-friendly App Router build needs no server secrets.

---

## Production swap-ins (engineering notes)

- **Vector store.** The in-memory cosine store is the right default for corpora
  that fit in RAM and gives exact results with zero dependencies. For larger
  corpora, implement the `store.VectorStore` interface against **Qdrant** or
  **pgvector** — nothing in `rag` or `api` changes. The interface is the seam.
- **Persistence.** Set `RAG_PERSIST_PATH` to keep the corpus across restarts via
  an atomic JSON snapshot. (For multi-node, move to the database backend above.)
- **Chunking.** Character windows keep the backend dependency-free and portable;
  swapping in a real tokenizer is a localized change in `internal/rag/chunk.go`.
- **Embedding dimensionality.** `GEMINI_EMBED_DIM` truncates embeddings via the
  SDK's `OutputDimensionality` for cheaper storage/compare with negligible
  retrieval-quality loss.
- **Threshold tuning.** `RAG_ABSTAIN_THRESHOLD` trades grounding vs abstention.
  Raise it to abstain more aggressively (fewer hallucinations, more "I don't
  knows"); lower it for more coverage. The eval is how you'd pick a value
  empirically.

---

## Testing

```bash
cd backend
go test ./...            # deterministic, no API key, faked Gemini seam
go test ./... -race      # what CI runs
```

CI ([.github/workflows/ci.yml](.github/workflows/ci.yml)) runs two jobs on every
push/PR with **no secrets**: backend (`vet` → `build` → `test -race`) and frontend
(`lint` → `typecheck` → `build`). The eval is deliberately excluded from CI
because it needs a real API key; run it locally.

---

## License

MIT © 2026 Charan Goriparthi — see [LICENSE](LICENSE).
