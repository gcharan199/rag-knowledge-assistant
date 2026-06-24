// Splits an answer string into text + citation tokens so the UI can render
// bracketed markers like [1] as interactive chips that scroll to the matching
// source. Pure and dependency-free for easy reasoning and testing.

export type AnswerSegment =
  | { type: "text"; value: string }
  | { type: "cite"; index: number };

const CITE_RE = /\[(\d+)\]/g;

/**
 * parseAnswer turns "Paris is the capital [1] of France [2]." into an ordered
 * list of text and citation segments. Citation indices are 1-based, matching
 * the backend's numbered passages.
 */
export function parseAnswer(answer: string): AnswerSegment[] {
  const segments: AnswerSegment[] = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;

  CITE_RE.lastIndex = 0;
  while ((match = CITE_RE.exec(answer)) !== null) {
    if (match.index > lastIndex) {
      segments.push({ type: "text", value: answer.slice(lastIndex, match.index) });
    }
    const n = Number.parseInt(match[1] ?? "", 10);
    if (!Number.isNaN(n)) {
      segments.push({ type: "cite", index: n });
    }
    lastIndex = match.index + match[0].length;
  }
  if (lastIndex < answer.length) {
    segments.push({ type: "text", value: answer.slice(lastIndex) });
  }
  return segments;
}

/** citedIndices returns the unique, sorted 1-based citation numbers used. */
export function citedIndices(answer: string): number[] {
  const seen = new Set<number>();
  CITE_RE.lastIndex = 0;
  let match: RegExpExecArray | null;
  while ((match = CITE_RE.exec(answer)) !== null) {
    const n = Number.parseInt(match[1] ?? "", 10);
    if (!Number.isNaN(n)) seen.add(n);
  }
  return [...seen].sort((a, b) => a - b);
}
