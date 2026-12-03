package govt

import "testing"

func TestGhosttyTerminalScrollUpPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1;5HA\x1b[2;5HB\x1b[3;5HC\x1b[SX")
	if got := ghosttyScreenText(term, true); got != "    B\n    C\n\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalScrollDownPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 10})
	term.WriteString("\x1b[1;5HA\x1b[2;5HB\x1b[3;5HC\x1b[TX")
	if got := ghosttyScreenText(term, true); got != "\n    A\n    B\nX   C" {
		t.Fatalf("text = %q", got)
	}
}
