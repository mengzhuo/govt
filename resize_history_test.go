package govt

import (
	"strings"
	"testing"
)

func TestResizeKeepsHistoryWhenActiveBlank(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("a\r\nb\r\nc\r\nd\r\n")
	term.WriteString("\x1b[2J")
	before := term.HistoryLen()
	term.Resize(6, 3)
	if got := term.HistoryLen(); got != before {
		t.Fatalf("history after resize = %d, want %d", got, before)
	}
}

func TestReflowKeepsRingLimit(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 100})
	term.WriteString(strings.Repeat("x\r\n", 30))
	before := term.primary.scrollback.limit
	if before != 100 {
		t.Fatalf("ring limit = %d, want 100", before)
	}
	if got := cap(term.primary.scrollback.buf); got != 32 {
		t.Fatalf("decode cache cap = %d, want 32", got)
	}
	term.Resize(12, 3)
	if got := term.primary.scrollback.limit; got != before {
		t.Fatalf("ring limit after reflow = %d, want %d", got, before)
	}
}
