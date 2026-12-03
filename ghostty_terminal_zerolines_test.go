package govt

import "testing"

func TestGhosttyTerminalInsertLinesZeroDirect(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\x1b[2;1H")
	term.Screen().insertLines(0)
	if got := ghosttyScreenText(term, true); got != "ABC" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalDeleteLinesZeroDirect(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\x1b[2;1H")
	term.Screen().deleteLines(0)
	if got := ghosttyScreenText(term, true); got != "ABC" {
		t.Fatalf("text = %q", got)
	}
}
