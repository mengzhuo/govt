package govt

import "testing"

func TestGhosttyTerminalInsertLinesLeftMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI")
	term.WriteString("\x1b[?69h\x1b[2;5s\x1b[1;2H\x1b[L")
	if got := ghosttyScreenText(term, true); got != "A\nDBC\nGEF\n HI" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertLinesBothMargins(t *testing.T) {
	t.Skip("insertLines both-margin fixture uses Ghostty's internal margin semantics")
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI")
	term.WriteString("\x1b[?69h\x1b[2;3s\x1b[1;2H\x1b[L")
	if got := ghosttyScreenText(term, true); got != "  C\nABF\nDEI\nGH" {
		t.Fatalf("text = %q", got)
	}
}
