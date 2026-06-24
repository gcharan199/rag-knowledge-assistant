"use client";

import { useCallback, useRef, useState } from "react";
import { api, ApiError } from "@/lib/api";
import type { DocumentSummary } from "@/lib/types";

interface DocumentPanelProps {
  documents: DocumentSummary[];
  onIngested: () => void;
}

/**
 * The documents panel: paste text or upload a .txt/.md file to ingest, and see
 * the corpus that has been embedded so far. Ingestion is the left half of the
 * RAG pipeline; the list makes the otherwise-invisible vector store tangible.
 */
export function DocumentPanel({ documents, onIngested }: DocumentPanelProps) {
  const [title, setTitle] = useState("");
  const [text, setText] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [lastResult, setLastResult] = useState<string | null>(null);
  const fileInput = useRef<HTMLInputElement>(null);

  const totalChunks = documents.reduce((n, d) => n + d.chunkCount, 0);

  const handleFile = useCallback((file: File) => {
    const reader = new FileReader();
    reader.onload = () => {
      setText(String(reader.result ?? ""));
      // Default the title to the filename (sans extension) if empty.
      setTitle((cur) => cur || file.name.replace(/\.(txt|md|markdown)$/i, ""));
    };
    reader.readAsText(file);
  }, []);

  const submit = useCallback(async () => {
    setError(null);
    setLastResult(null);
    if (!title.trim() || !text.trim()) {
      setError("Both a title and some text are required.");
      return;
    }
    setBusy(true);
    try {
      const res = await api.ingest(title.trim(), text.trim());
      setLastResult(
        `Ingested “${res.title}” — ${res.chunkCount} chunk${res.chunkCount === 1 ? "" : "s"} embedded.`,
      );
      setTitle("");
      setText("");
      if (fileInput.current) fileInput.current.value = "";
      onIngested();
    } catch (e) {
      setError(e instanceof ApiError ? e.message : "Failed to ingest document.");
    } finally {
      setBusy(false);
    }
  }, [title, text, onIngested]);

  return (
    <aside className="flex h-full flex-col gap-5">
      <div>
        <div className="mb-3 flex items-baseline justify-between">
          <h2 className="font-mono text-[0.7rem] uppercase tracking-[0.22em] text-faint">
            Knowledge Base
          </h2>
          <span className="font-mono text-[0.7rem] text-faint">
            {documents.length} doc{documents.length === 1 ? "" : "s"} · {totalChunks} chunks
          </span>
        </div>

        {/* Ingest form */}
        <div className="rounded-xl border border-line bg-ink-800/60 p-4">
          <label className="block">
            <span className="mb-1.5 block font-mono text-[0.66rem] uppercase tracking-[0.16em] text-faint">
              Title
            </span>
            <input
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="e.g. Company Handbook"
              className="w-full rounded-md border border-line bg-ink-900 px-3 py-2 font-mono text-[0.85rem] text-parchment placeholder:text-faint/70 focus:border-signal-dim"
            />
          </label>

          <label className="mt-3 block">
            <span className="mb-1.5 block font-mono text-[0.66rem] uppercase tracking-[0.16em] text-faint">
              Text
            </span>
            <textarea
              value={text}
              onChange={(e) => setText(e.target.value)}
              placeholder="Paste document text here…"
              rows={6}
              className="w-full resize-y rounded-md border border-line bg-ink-900 px-3 py-2 font-mono text-[0.85rem] leading-relaxed text-parchment placeholder:text-faint/70 focus:border-signal-dim"
            />
          </label>

          <div className="mt-3 flex items-center gap-2">
            <button
              type="button"
              onClick={submit}
              disabled={busy}
              className="inline-flex items-center gap-2 rounded-md bg-signal px-3.5 py-2 font-mono text-[0.78rem] font-700 uppercase tracking-[0.1em] text-ink-900 transition-all hover:bg-cite disabled:cursor-not-allowed disabled:opacity-50"
            >
              {busy ? "Embedding…" : "Ingest"}
            </button>

            <label className="inline-flex cursor-pointer items-center gap-1.5 rounded-md border border-line px-3 py-2 font-mono text-[0.74rem] text-muted transition-colors hover:border-ink-600 hover:text-parchment">
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <path
                  d="M12 16V4m0 0L7 9m5-5l5 5M5 20h14"
                  stroke="currentColor"
                  strokeWidth="1.7"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                />
              </svg>
              Upload .txt / .md
              <input
                ref={fileInput}
                type="file"
                accept=".txt,.md,.markdown,text/plain,text/markdown"
                className="hidden"
                onChange={(e) => {
                  const f = e.target.files?.[0];
                  if (f) handleFile(f);
                }}
              />
            </label>
          </div>

          {error && (
            <p className="mt-3 font-mono text-[0.76rem] text-[#e07a6b]">{error}</p>
          )}
          {lastResult && (
            <p className="mt-3 font-mono text-[0.76rem] text-signal">{lastResult}</p>
          )}
        </div>
      </div>

      {/* Ingested documents list */}
      <div className="min-h-0 flex-1">
        {documents.length === 0 ? (
          <div className="rounded-xl border border-dashed border-line/80 p-5 text-center">
            <p className="font-mono text-[0.78rem] text-faint">
              No documents yet. Ingest one above (or load the demo corpus) to start
              asking questions.
            </p>
          </div>
        ) : (
          <ul className="space-y-2">
            {documents.map((d) => (
              <li
                key={d.id}
                className="group flex items-center justify-between gap-3 rounded-lg border border-line bg-ink-800/40 px-3.5 py-2.5 transition-colors hover:border-ink-600"
              >
                <div className="flex min-w-0 items-center gap-2.5">
                  <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-signal-dim group-hover:bg-signal" />
                  <span className="truncate font-display text-[0.95rem] text-parchment">
                    {d.title}
                  </span>
                </div>
                <span className="shrink-0 font-mono text-[0.68rem] text-faint">
                  {d.chunkCount} chunk{d.chunkCount === 1 ? "" : "s"}
                </span>
              </li>
            ))}
          </ul>
        )}
      </div>
    </aside>
  );
}
