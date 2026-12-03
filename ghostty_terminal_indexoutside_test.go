package govt

import "testing"

func TestGhosttyTerminalIndexOutsideRegion(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("\x1b[3;5r\x1bD")
	if c := term.Cursor(); c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyTerminalIndexBelowRegion(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("\x1b[2;3r\x1b[5;1HA\x1bDB")
	if got := ghosttyScreenText(term, true); got != "\n\n\n\nAB" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalIndexTop(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\x1bDX")
	if got := ghosttyScreenText(term, true); got != "A\n X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalIndexInsideRegion(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[2;4rA\x1bDX")
	if got := ghosttyScreenText(term, true); got != "A\n X" {
		t.Fatalf("text = %q", got)
	}
}
