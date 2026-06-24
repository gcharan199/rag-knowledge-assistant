// Package rag holds the retrieval-augmented-generation logic: chunking,
// retrieval, prompt assembly, and the abstention guardrail. The functions
// here are kept pure (no I/O, no SDK) so they are trivial to unit-test and
// so the abstention behaviour — the project's central correctness claim — is
// verifiable in isolation.
package rag

import "strings"

// Chunk splits text into overlapping windows of roughly size characters,
// preferring to break on paragraph and sentence boundaries so chunks stay
// semantically coherent. overlap characters are carried from the end of one
// chunk into the start of the next so a fact straddling a boundary is not
// lost. The returned slices are trimmed and never empty.
//
// Character-based windowing (rather than a tokenizer) keeps the backend
// dependency-free and portable; for English prose ~4 chars/token makes the
// defaults (900/150) land near a 225/40 token window.
func Chunk(text string, size, overlap int) []string {
	text = strings.TrimSpace(normalizeNewlines(text))
	if text == "" {
		return nil
	}
	if size <= 0 {
		size = 900
	}
	if overlap < 0 || overlap >= size {
		overlap = size / 6
	}

	// First split on blank lines (paragraphs). Paragraphs shorter than the
	// window are packed greedily; paragraphs longer than the window are hard-
	// split with overlap.
	paragraphs := splitParagraphs(text)

	var chunks []string
	var buf strings.Builder
	flush := func() {
		if buf.Len() > 0 {
			chunks = append(chunks, strings.TrimSpace(buf.String()))
			buf.Reset()
		}
	}

	for _, p := range paragraphs {
		if len(p) > size {
			// Oversized paragraph: flush whatever is buffered, then window it.
			flush()
			chunks = append(chunks, windowText(p, size, overlap)...)
			continue
		}
		// +2 accounts for the "\n\n" join we add between packed paragraphs.
		if buf.Len() > 0 && buf.Len()+len(p)+2 > size {
			flush()
		}
		if buf.Len() > 0 {
			buf.WriteString("\n\n")
		}
		buf.WriteString(p)
	}
	flush()

	return chunks
}

// windowText hard-splits a single long string into overlapping windows on
// rune boundaries, biasing each cut toward the nearest preceding whitespace
// so words are not severed mid-token. The next window starts `overlap` runes
// before the previous cut, carrying shared context across the boundary.
func windowText(s string, size, overlap int) []string {
	runes := []rune(s)
	var out []string

	start := 0
	for start < len(runes) {
		end := start + size
		if end >= len(runes) {
			out = append(out, strings.TrimSpace(string(runes[start:])))
			break
		}
		// Pull the cut back to the last space within the window so we break
		// between words rather than inside one. Don't pull back past the
		// window midpoint, or windows could collapse toward zero length.
		cut := end
		for cut > start+size/2 && !isSpace(runes[cut]) {
			cut--
		}
		if cut <= start+size/2 {
			cut = end // no good boundary found; accept the hard cut
		}
		out = append(out, strings.TrimSpace(string(runes[start:cut])))

		// Advance, retaining `overlap` runes of shared context. The guard
		// guarantees forward progress even for pathological inputs.
		next := cut - overlap
		if next <= start {
			next = cut
		}
		start = next
	}
	return out
}

func splitParagraphs(text string) []string {
	raw := strings.Split(text, "\n\n")
	var out []string
	for _, p := range raw {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return []string{text}
	}
	return out
}

func normalizeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func isSpace(r rune) bool {
	return r == ' ' || r == '\n' || r == '\t'
}
