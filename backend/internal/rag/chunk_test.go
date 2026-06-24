package rag

import (
	"strings"
	"testing"
)

func TestChunkEmpty(t *testing.T) {
	if got := Chunk("   \n\n  ", 100, 20); got != nil {
		t.Fatalf("blank text should yield no chunks, got %v", got)
	}
}

func TestChunkShortTextSingleChunk(t *testing.T) {
	got := Chunk("A short sentence.", 100, 20)
	if len(got) != 1 {
		t.Fatalf("want 1 chunk, got %d: %v", len(got), got)
	}
	if got[0] != "A short sentence." {
		t.Fatalf("unexpected chunk: %q", got[0])
	}
}

func TestChunkPacksParagraphs(t *testing.T) {
	text := "Para one is here.\n\nPara two is here.\n\nPara three is here."
	// Window large enough to pack all three paragraphs together.
	got := Chunk(text, 1000, 100)
	if len(got) != 1 {
		t.Fatalf("want all paragraphs packed into 1 chunk, got %d: %v", len(got), got)
	}
	for _, p := range []string{"Para one", "Para two", "Para three"} {
		if !strings.Contains(got[0], p) {
			t.Fatalf("chunk missing %q: %q", p, got[0])
		}
	}
}

func TestChunkSplitsLongParagraphWithOverlap(t *testing.T) {
	// Build a single long paragraph (no blank lines) of ~30 words.
	words := make([]string, 60)
	for i := range words {
		words[i] = "word" + string(rune('a'+i%26))
	}
	text := strings.Join(words, " ")

	size, overlap := 80, 20
	got := Chunk(text, size, overlap)
	if len(got) < 2 {
		t.Fatalf("long paragraph should split into multiple chunks, got %d", len(got))
	}
	// Every chunk should be non-empty and (modulo word-boundary slack) within
	// a reasonable bound of the requested size.
	for i, c := range got {
		if strings.TrimSpace(c) == "" {
			t.Fatalf("chunk %d is empty", i)
		}
		if len([]rune(c)) > size+overlap {
			t.Fatalf("chunk %d too long (%d runes): %q", i, len([]rune(c)), c)
		}
	}
	// Overlap property: consecutive chunks should share some trailing/leading
	// words. Check that the last word of chunk i reappears near the start of i+1.
	for i := 0; i+1 < len(got); i++ {
		lastWords := strings.Fields(got[i])
		if len(lastWords) == 0 {
			continue
		}
		tail := lastWords[len(lastWords)-1]
		if !strings.Contains(got[i+1], tail) {
			// Overlap is approximate near word boundaries; require at least one
			// of the final two words to carry over.
			if len(lastWords) >= 2 && !strings.Contains(got[i+1], lastWords[len(lastWords)-2]) {
				t.Fatalf("no overlap between chunk %d and %d", i, i+1)
			}
		}
	}
}

func TestChunkNeverEmptyOrWhitespaceOnly(t *testing.T) {
	text := strings.Repeat("alpha beta gamma delta ", 50)
	for _, c := range Chunk(text, 50, 10) {
		if strings.TrimSpace(c) != c {
			t.Fatalf("chunk has surrounding whitespace: %q", c)
		}
		if c == "" {
			t.Fatal("empty chunk produced")
		}
	}
}

func TestChunkNormalizesCRLF(t *testing.T) {
	got := Chunk("line one\r\n\r\nline two", 1000, 100)
	if len(got) != 1 {
		t.Fatalf("want 1 packed chunk, got %d: %v", len(got), got)
	}
	if strings.Contains(got[0], "\r") {
		t.Fatalf("CR not normalised: %q", got[0])
	}
}
