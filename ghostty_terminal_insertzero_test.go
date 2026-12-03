package govt

import "testing"

func TestGhosttyTerminalInsertBlanksZero(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("AB")
	term.Screen().insertChars(0)
	if got := ghosttyScreenText(term, true); got != "AB" {
		t.Fatalf("text = %q", got)
	}
}
