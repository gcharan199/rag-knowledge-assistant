"use client";

import { forwardRef } from "react";
import type { Source } from "@/lib/types";

interface SourcesPanelProps {
  sources: Source[];
  activeIndex: number | null;
  registerRef: (index: number, el: HTMLLIElement | null) => void;
}

/** Maps a cosine similarity (~0..1) to a 0..100 confidence bar width. */
function scorePercent(score: number): number {
  return Math.max(0, Math.min(100, Math.round(score * 100)));
}

/**
 * The sources panel lists each retrieved passage that backs the answer, with its
 * title, chunk index, snippet, and a similarity meter. Cited passages can be
 * highlighted from the answer's citation chips.
 */
export const SourcesPanel = forwardRef<HTMLDivElement, SourcesPanelProps>(
  function SourcesPanel({ sources, activeIndex, registerRef }, ref) {
    if (sources.length === 0) return null;

    return (
      <div ref={ref} className="mt-7">
        <div className="mb-3 flex items-center gap-3">
          <h3 className="font-mono text-[0.7rem] uppercase tracking-[0.22em] text-faint">
            Sources
          </h3>
          <span className="h-px flex-1 bg-line" />
          <span className="font-mono text-[0.7rem] text-faint">
            {sources.length} passage{sources.length === 1 ? "" : "s"}
          </span>
        </div>

        <ol className="space-y-2.5">
          {sources.map((s, i) => {
            const num = i + 1;
            const isActive = activeIndex === num;
            const pct = scorePercent(s.score);
            return (
              <li
                key={`${s.docTitle}-${s.chunkIndex}-${i}`}
                ref={(el) => registerRef(num, el)}
                className={[
                  "scroll-mt-24 rounded-lg border bg-ink-800/70 p-3.5 transition-all duration-300",
                  isActive
                    ? "border-signal/70 shadow-[0_0_0_1px_var(--signal-dim),0_8px_30px_-12px_rgba(232,163,61,0.5)]"
                    : "border-line hover:border-ink-600",
                ].join(" ")}
              >
                <div className="flex items-baseline justify-between gap-3">
                  <div className="flex min-w-0 items-baseline gap-2">
                    <span
                      className={[
                        "inline-flex h-5 min-w-5 items-center justify-center rounded border px-1 font-mono text-[0.68rem] font-700",
                        isActive
                          ? "border-signal bg-signal text-ink-900"
                          : "border-signal-dim/50 bg-signal/10 text-cite",
                      ].join(" ")}
                    >
                      {num}
                    </span>
                    <span className="truncate font-display text-[0.95rem] font-600 text-parchment">
                      {s.docTitle}
                    </span>
                    <span className="shrink-0 font-mono text-[0.68rem] text-faint">
                      chunk #{s.chunkIndex}
                    </span>
                  </div>
                  <span className="shrink-0 font-mono text-[0.72rem] tabular-nums text-signal">
                    {s.score.toFixed(3)}
                  </span>
                </div>

                <p className="mt-2 font-mono text-[0.82rem] leading-relaxed text-muted">
                  {s.snippet}
                </p>

                {/* Similarity meter */}
                <div
                  className="mt-2.5 h-1 w-full overflow-hidden rounded-full bg-ink-600"
                  role="meter"
                  aria-valuenow={pct}
                  aria-valuemin={0}
                  aria-valuemax={100}
                  aria-label={`Similarity ${pct} percent`}
                >
                  <div
                    className="h-full rounded-full bg-gradient-to-r from-signal-dim to-signal transition-[width] duration-500"
                    style={{ width: `${pct}%` }}
                  />
                </div>
              </li>
            );
          })}
        </ol>
      </div>
    );
  },
);
