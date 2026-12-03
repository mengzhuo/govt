package govt

import "testing"

func TestGhosttyTerminalPrintRepeat(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\x1b[b")
	if got := ghosttyScreenText(term, true); got != "AA" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalPrintRepeatWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("    A\x1b[b")
	if got := ghosttyScreenText(term, true); got != "    A\nA" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalPrintRepeatEmpty(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[b")
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}
