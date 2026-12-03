package govt

import "testing"

func TestGhosttyTerminalDeleteLinesLarge(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\r\nB\r\nC\r\nD\r\nE\x1b[2;1H\x1b[100MX")
	if got := ghosttyScreenText(term, true); got != "A\nX" {
		t.Fatalf("text = %q", got)
	}
}
