package govt

import "testing"

func TestGhosttyTerminalDeleteCharsZero(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[1;2H")
	term.Screen().deleteChars(0)
	if got := ghosttyScreenText(term, true); got != "ABCDE" {
		t.Fatalf("text = %q", got)
	}
}
