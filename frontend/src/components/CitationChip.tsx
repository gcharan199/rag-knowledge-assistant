"use client";

interface CitationChipProps {
  index: number;
  onActivate: (index: number) => void;
  active?: boolean;
}

/**
 * An inline, clickable citation marker ([1]) rendered within an answer. Clicking
 * it scrolls to and highlights the matching source. It is a real button for
 * keyboard and screen-reader accessibility.
 */
export function CitationChip({ index, onActivate, active }: CitationChipProps) {
  return (
    <button
      type="button"
      onClick={() => onActivate(index)}
      aria-label={`Jump to source ${index}`}
      className={[
        "mx-0.5 inline-flex h-[1.15rem] min-w-[1.15rem] translate-y-[-1px] items-center justify-center",
        "rounded-[5px] border px-1 align-middle font-mono text-[0.68rem] font-700 leading-none",
        "transition-colors duration-150",
        active
          ? "border-signal bg-signal text-ink-900"
          : "border-signal-dim/60 bg-signal/10 text-cite hover:bg-signal/20",
      ].join(" ")}
    >
      {index}
    </button>
  );
}
