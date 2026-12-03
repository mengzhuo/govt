package govt

import "testing"

func TestGhosttyTerminalIndex(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("\x1bDA")
	if got := ghosttyScreenText(term, true); got != "\nA" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalIndexBottom(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("\x1b[5;1HA\x1b[D\x1bDB")
	if got := ghosttyScreenText(term, true); got != "\n\n\nA\nB" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalIndexHyperlink(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("\x1b[5;1H\x1b]8;;http://example.com\x1b\\A\x1b]8;;\x1b\\\x1b[D\x1bDB")
	if got := ghosttyScreenText(term, true); got != "\n\n\nA\nB" {
		t.Fatalf("text = %q", got)
	}
	if term.Cell(0, 3).Link == 0 {
		t.Fatal("link lost")
	}
}
