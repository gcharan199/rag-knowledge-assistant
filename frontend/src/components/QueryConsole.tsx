"use client";

import { useState, type FormEvent } from "react";

interface QueryConsoleProps {
  onSubmit: (question: string) => void;
  busy: boolean;
  disabled: boolean;
  suggestions: string[];
}

/**
 * The query box: a terminal-style prompt where the user asks a question. Shows
 * suggested questions when present to make the first interaction frictionless.
 */
export function QueryConsole({ onSubmit, busy, disabled, suggestions }: QueryConsoleProps) {
  const [value, setValue] = useState("");

  function handleSubmit(e: FormEvent) {
    e.preventDefault();
    const q = value.trim();
    if (!q || busy || disabled) return;
    onSubmit(q);
  }

  return (
    <div>
      <form onSubmit={handleSubmit}>
        <div
          className={[
            "group flex items-center gap-3 rounded-xl border bg-ink-800/70 px-4 py-3 transition-colors",
            disabled ? "border-line opacity-60" : "border-line focus-within:border-signal-dim",
          ].join(" ")}
        >
          <span className="select-none font-mono text-[1rem] text-signal" aria-hidden="true">
            ?
          </span>
          <input
            value={value}
            onChange={(e) => setValue(e.target.value)}
            disabled={disabled || busy}
            placeholder={
              disabled
                ? "Ingest a document first…"
                : "Ask a question about your documents…"
            }
            aria-label="Ask a question about your documents"
            className="min-w-0 flex-1 bg-transparent font-mono text-[0.95rem] text-parchment placeholder:text-faint focus:outline-none"
          />
          <button
            type="submit"
            disabled={disabled || busy || !value.trim()}
            className="inline-flex shrink-0 items-center gap-2 rounded-lg bg-signal px-4 py-1.5 font-mono text-[0.76rem] font-700 uppercase tracking-[0.1em] text-ink-900 transition-all hover:bg-cite disabled:cursor-not-allowed disabled:opacity-40"
          >
            {busy ? (
              <>
                <span className="inline-block h-3 w-3 animate-spin rounded-full border-2 border-ink-900/40 border-t-ink-900" />
                Retrieving
              </>
            ) : (
              "Ask"
            )}
          </button>
        </div>
      </form>

      {!disabled && suggestions.length > 0 && (
        <div className="mt-3 flex flex-wrap gap-2">
          <span className="self-center font-mono text-[0.66rem] uppercase tracking-[0.16em] text-faint">
            Try
          </span>
          {suggestions.map((s) => (
            <button
              key={s}
              type="button"
              disabled={busy}
              onClick={() => {
                setValue(s);
                onSubmit(s);
              }}
              className="rounded-full border border-line bg-ink-800/50 px-3 py-1 font-mono text-[0.72rem] text-muted transition-colors hover:border-signal-dim hover:text-cite disabled:opacity-50"
            >
              {s}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
