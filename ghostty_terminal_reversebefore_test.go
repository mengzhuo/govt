package govt

import "testing"

func TestGhosttyTerminalReverseWrapBeforeLeft(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?7h\x1b[?45h\x1b[3;5r\x1b[DX")
	if got := ghosttyScreenText(term, true); got != "\n\nX" {
		t.Fatalf("text = %q", got)
	}
}
