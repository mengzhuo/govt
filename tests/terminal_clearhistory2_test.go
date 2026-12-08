package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalClearHistory(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ClearHistory()
	if got := term.ScrollbackLen(); got != 0 {
		t.Fatalf("history = %d", got)
	}
	if got := viewportText(term); got != "3\n4\n5" {
		t.Fatalf("viewport = %q", got)
	}
}

func TestTerminalClearHistoryScrolled(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToRow(0)
	before := viewportText(term)
	if before == "3\n4\n5" {
		t.Fatalf("not scrolled = %q", before)
	}
	term.ClearHistory()
	if got := viewportText(term); got != "3\n4\n5" {
		t.Fatalf("viewport = %q", got)
	}
}

func TestTerminalClearHistoryAlt(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.WriteString("\x1b[?1049h")
	term.ClearHistory()
	if got := term.ScrollbackLen(); got != 0 {
		t.Fatalf("history = %d", got)
	}
	term.WriteString("\x1b[?1049l")
	if got := viewportText(term); got != "3\n4\n5" {
		t.Fatalf("viewport = %q", got)
	}
}

func TestTerminalClearHistoryAltRows(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("\x1b[?1049hX")
	term.ClearHistory()
	if got := viewportText(term); got != "X" {
		t.Fatalf("alt = %q", got)
	}
}
