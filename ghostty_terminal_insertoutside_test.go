package govt

import "testing"

func TestGhosttyTerminalInsertLinesOutside(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI")
	term.WriteString("\x1b[3;5r\x1b[2;2H\x1b[L")
	if got := ghosttyScreenText(term, true); got != "ABC\nDEF\nGHI" {
		t.Fatalf("text = %q", got)
	}
}
