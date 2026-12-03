package govt

import "testing"

func TestGhosttyTerminalDeleteLinesOutside(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\r\nB\r\nC\r\nD")
	term.WriteString("\x1b[2;4r\x1b[5;1H\x1b[M")
	if got := ghosttyScreenText(term, true); got != "A\nB\nC\nD" {
		t.Fatalf("text = %q", got)
	}
}
