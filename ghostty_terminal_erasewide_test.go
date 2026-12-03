package govt

import "testing"

func TestGhosttyTerminalEraseCharsZero(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\x1b[1;1H\x1b[0X")
	if got := ghosttyScreenText(term, true); got != "ABCDE" {
		t.Fatalf("text = %q", got)
	}
}
