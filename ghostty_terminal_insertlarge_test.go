package govt

import "testing"

func TestGhosttyTerminalInsertBlanksLarge(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	scr := term.Screen()
	scr.setLeftRightMargins(2, 4)
	scr.setCursor(2, 0)
	scr.insertChars(140)
	term.WriteString("X")
	if got := ghosttyScreenText(term, true); got != "  X" {
		t.Fatalf("text = %q", got)
	}
}
