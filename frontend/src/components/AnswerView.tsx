"use client";

import { useCallback, useRef, useState } from "react";
import type { QueryAnswer } from "@/lib/types";
import { parseAnswer } from "@/lib/citations";
import { CitationChip } from "./CitationChip";
import { SourcesPanel } from "./SourcesPanel";

interface AnswerViewProps {
  result: QueryAnswer;
  question: string;
}

/**
 * Renders a completed query result: the question echoed back, the grounded
 * answer with inline citation chips, and the linked sources panel — or, when the
 * system abstained, a distinct, calm "I don't know" state that makes the
 * honesty of the guardrail visible rather than hiding it.
 */
export function AnswerView({ result, question }: AnswerViewProps) {
  const [activeIndex, setActiveIndex] = useState<number | null>(null);
  const sourceRefs = useRef<Map<number, HTMLLIElement>>(new Map());

  const registerRef = useCallback((index: number, el: HTMLLIElement | null) => {
    if (el) sourceRefs.current.set(index, el);
    else sourceRefs.current.delete(index);
  }, []);

  const handleActivate = useCallback((index: number) => {
    setActiveIndex(index);
    const el = sourceRefs.current.get(index);
    el?.scrollIntoView({ behavior: "smooth", block: "center" });
    // Clear the highlight after the pulse so re-clicking re-triggers it.
    window.setTimeout(() => setActiveIndex((cur) => (cur === index ? null : cur)), 2200);
  }, []);

  return (
    <section
      className="animate-fade-up rounded-2xl border border-line bg-ink-800/40 p-5 backdrop-blur-sm sm:p-6"
      aria-live="polite"
    >
      {/* Echoed question */}
      <div className="mb-4 flex items-start gap-2.5">
        <span className="mt-[3px] font-mono text-[0.8rem] text-signal">{">"}</span>
        <p className="font-mono text-[0.92rem] leading-relaxed text-muted">{question}</p>
      </div>

      {result.abstained ? <AbstainState /> : <GroundedAnswer answer={result.answer} onActivate={handleActivate} activeIndex={activeIndex} />}

      {!result.abstained && (
        <SourcesPanel
          sources={result.sources}
          activeIndex={activeIndex}
          registerRef={registerRef}
        />
      )}
    </section>
  );
}

function GroundedAnswer({
  answer,
  onActivate,
  activeIndex,
}: {
  answer: string;
  onActivate: (i: number) => void;
  activeIndex: number | null;
}) {
  const segments = parseAnswer(answer);
  return (
    <div>
      <div className="mb-3 flex items-center gap-2">
        <span className="inline-block h-1.5 w-1.5 rounded-full bg-signal shadow-[0_0_8px_var(--signal)]" />
        <span className="font-mono text-[0.66rem] uppercase tracking-[0.22em] text-signal">
          Grounded answer
        </span>
      </div>
      <p className="font-display text-[1.18rem] leading-[1.65] text-parchment sm:text-[1.28rem]">
        {segments.map((seg, i) =>
          seg.type === "text" ? (
            <span key={i}>{seg.value}</span>
          ) : (
            <CitationChip
              key={i}
              index={seg.index}
              onActivate={onActivate}
              active={activeIndex === seg.index}
            />
          ),
        )}
      </p>
    </div>
  );
}

function AbstainState() {
  return (
    <div className="rounded-xl border border-abstain/30 bg-abstain/5 p-5">
      <div className="mb-2.5 flex items-center gap-2">
        <svg
          width="15"
          height="15"
          viewBox="0 0 24 24"
          fill="none"
          className="text-abstain"
          aria-hidden="true"
        >
          <circle cx="12" cy="12" r="9" stroke="currentColor" strokeWidth="1.6" />
          <path
            d="M12 7.5v5"
            stroke="currentColor"
            strokeWidth="1.8"
            strokeLinecap="round"
          />
          <circle cx="12" cy="16" r="0.9" fill="currentColor" />
        </svg>
        <span className="font-mono text-[0.66rem] uppercase tracking-[0.22em] text-abstain">
          Abstained — no hallucination
        </span>
      </div>
      <p className="font-display text-[1.12rem] italic leading-relaxed text-parchment/90">
        I don&apos;t know based on the provided documents.
      </p>
      <p className="mt-3 font-mono text-[0.78rem] leading-relaxed text-faint">
        The retrieved passages weren&apos;t similar enough to your question to
        support a grounded answer. Rather than guess, the assistant declines. Try
        ingesting a document that covers this topic, or rephrasing.
      </p>
    </div>
  );
}
