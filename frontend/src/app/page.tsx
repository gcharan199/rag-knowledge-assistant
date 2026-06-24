"use client";

import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "@/lib/api";
import type { DocumentSummary, QueryAnswer } from "@/lib/types";
import { demoDocs, demoSuggestions } from "@/lib/demo";
import { DocumentPanel } from "@/components/DocumentPanel";
import { QueryConsole } from "@/components/QueryConsole";
import { AnswerView } from "@/components/AnswerView";

type Backend = "checking" | "online" | "offline";

interface ResultState {
  question: string;
  answer: QueryAnswer;
}

export default function Home() {
  const [documents, setDocuments] = useState<DocumentSummary[]>([]);
  const [backend, setBackend] = useState<Backend>("checking");
  const [result, setResult] = useState<ResultState | null>(null);
  const [querying, setQuerying] = useState(false);
  const [queryError, setQueryError] = useState<string | null>(null);
  const [loadingDemo, setLoadingDemo] = useState(false);

  const refreshDocuments = useCallback(async () => {
    try {
      const res = await api.listDocuments();
      setDocuments(res.documents);
      setBackend("online");
    } catch {
      setBackend("offline");
    }
  }, []);

  useEffect(() => {
    void refreshDocuments();
  }, [refreshDocuments]);

  const handleQuery = useCallback(async (question: string) => {
    setQuerying(true);
    setQueryError(null);
    try {
      const answer = await api.query(question);
      setResult({ question, answer });
    } catch (e) {
      setQueryError(e instanceof ApiError ? e.message : "Query failed.");
    } finally {
      setQuerying(false);
    }
  }, []);

  const loadDemo = useCallback(async () => {
    setLoadingDemo(true);
    setQueryError(null);
    try {
      for (const doc of demoDocs) {
        await api.ingest(doc.title, doc.text);
      }
      await refreshDocuments();
    } catch (e) {
      setQueryError(e instanceof ApiError ? e.message : "Failed to load demo corpus.");
    } finally {
      setLoadingDemo(false);
    }
  }, [refreshDocuments]);

  const hasDocs = documents.length > 0;

  return (
    <main className="mx-auto min-h-screen w-full max-w-[1180px] px-5 py-8 sm:px-8 sm:py-12">
      <Header backend={backend} apiBase={api.apiBase} />

      <div className="mt-10 grid gap-8 lg:grid-cols-[minmax(0,360px)_minmax(0,1fr)]">
        {/* Left: knowledge base */}
        <DocumentPanel documents={documents} onIngested={refreshDocuments} />

        {/* Right: query + answer */}
        <div className="flex flex-col gap-6">
          {!hasDocs && backend === "online" && (
            <DemoBanner onLoad={loadDemo} loading={loadingDemo} />
          )}

          {backend === "offline" && <OfflineBanner apiBase={api.apiBase} onRetry={refreshDocuments} />}

          <QueryConsole
            onSubmit={handleQuery}
            busy={querying}
            disabled={!hasDocs || backend !== "online"}
            suggestions={hasDocs ? demoSuggestions : []}
          />

          {queryError && (
            <p className="rounded-lg border border-[#5c2f2c] bg-[#2a1715]/50 px-4 py-3 font-mono text-[0.8rem] text-[#e07a6b]">
              {queryError}
            </p>
          )}

          {result ? (
            <AnswerView key={result.question + result.answer.answer} result={result.answer} question={result.question} />
          ) : (
            <EmptyState hasDocs={hasDocs} />
          )}
        </div>
      </div>

      <Footer />
    </main>
  );
}

function Header({ backend, apiBase }: { backend: Backend; apiBase: string }) {
  const dot =
    backend === "online"
      ? "bg-signal shadow-[0_0_8px_var(--signal)]"
      : backend === "offline"
        ? "bg-[#e07a6b]"
        : "bg-faint animate-pulse";
  const label =
    backend === "online" ? "backend online" : backend === "offline" ? "backend offline" : "connecting…";

  return (
    <header className="flex flex-col gap-5 sm:flex-row sm:items-end sm:justify-between">
      <div>
        <div className="mb-3 inline-flex items-center gap-2 rounded-full border border-line bg-ink-800/60 px-3 py-1">
          <span className={`h-1.5 w-1.5 rounded-full ${dot}`} />
          <span className="font-mono text-[0.66rem] uppercase tracking-[0.18em] text-muted">
            {label}
          </span>
          <span className="font-mono text-[0.64rem] text-faint" title={apiBase}>
            · {apiBase.replace(/^https?:\/\//, "")}
          </span>
        </div>
        <h1 className="font-display text-[2.1rem] font-600 leading-[1.05] tracking-tight text-parchment sm:text-[2.8rem]">
          RAG Knowledge<br className="hidden sm:block" /> Assistant
        </h1>
        <p className="mt-3 max-w-xl font-mono text-[0.86rem] leading-relaxed text-muted">
          Ask questions over your own documents. Every answer is{" "}
          <span className="text-cite">grounded in retrieved passages</span>, cites its{" "}
          <span className="text-cite">sources</span>, and honestly says{" "}
          <span className="text-abstain">&ldquo;I don&apos;t know&rdquo;</span> when the
          corpus can&apos;t support an answer.
        </p>
      </div>
    </header>
  );
}

function DemoBanner({ onLoad, loading }: { onLoad: () => void; loading: boolean }) {
  return (
    <div className="flex flex-col items-start justify-between gap-3 rounded-xl border border-signal-dim/40 bg-signal/[0.06] p-4 sm:flex-row sm:items-center">
      <p className="font-mono text-[0.8rem] leading-relaxed text-muted">
        New here? Load a small demo corpus (Mars facts &amp; espresso basics) to see
        grounding and abstention in action.
      </p>
      <button
        type="button"
        onClick={onLoad}
        disabled={loading}
        className="shrink-0 rounded-md border border-signal/50 bg-signal/10 px-3.5 py-2 font-mono text-[0.74rem] font-700 uppercase tracking-[0.1em] text-cite transition-colors hover:bg-signal/20 disabled:opacity-50"
      >
        {loading ? "Loading…" : "Load demo corpus"}
      </button>
    </div>
  );
}

function OfflineBanner({ apiBase, onRetry }: { apiBase: string; onRetry: () => void }) {
  return (
    <div className="rounded-xl border border-[#5c2f2c] bg-[#2a1715]/40 p-4">
      <p className="font-mono text-[0.82rem] text-[#e9a193]">
        Can&apos;t reach the backend at{" "}
        <span className="text-[#e07a6b]">{apiBase}</span>. Start the Go server, then
        retry.
      </p>
      <button
        type="button"
        onClick={onRetry}
        className="mt-3 rounded-md border border-[#5c2f2c] px-3 py-1.5 font-mono text-[0.74rem] text-[#e9a193] transition-colors hover:bg-[#2a1715]"
      >
        Retry connection
      </button>
    </div>
  );
}

function EmptyState({ hasDocs }: { hasDocs: boolean }) {
  return (
    <div className="flex min-h-[220px] flex-col items-center justify-center rounded-2xl border border-dashed border-line/70 p-8 text-center">
      <div className="mb-4 font-mono text-[2rem] text-signal-dim/60">
        ?<span className="animate-cursor-blink text-signal">_</span>
      </div>
      <p className="max-w-sm font-mono text-[0.82rem] leading-relaxed text-faint">
        {hasDocs
          ? "Ask a question above. The assistant retrieves the most relevant passages, then answers only from them — citing each source."
          : "Ingest a document (or load the demo corpus) to start asking grounded, cited questions."}
      </p>
    </div>
  );
}

function Footer() {
  return (
    <footer className="mt-14 flex flex-col items-start justify-between gap-3 border-t border-line pt-6 sm:flex-row sm:items-center">
      <p className="font-mono text-[0.7rem] text-faint">
        Go + chi · in-memory vector store · Google Gemini embeddings + Flash
      </p>
      <p className="font-mono text-[0.7rem] text-faint">
        Grounded · Cited · Honest about what it doesn&apos;t know
      </p>
    </footer>
  );
}
