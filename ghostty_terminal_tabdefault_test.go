package govt

import "testing"

func TestGhosttyTerminalTabForwardDefault(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 3})
	term.WriteString("\x1b[IX")
	if c := term.Cursor(); c.X != 9 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := ghosttyScreenText(term, true); got != "        X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalTabBackwardDefault(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 3})
	term.WriteString("\x1b[9G\x1b[ZX")
	if c := term.Cursor(); c.X != 1 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := ghosttyScreenText(term, true); got != "X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalTabForwardCount(t *testing.T) {
	term := New(Options{Cols: 30, Rows: 3})
	term.WriteString("\x1b[2IX")
	if c := term.Cursor(); c.X != 17 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := ghosttyScreenText(term, true); got != "                X" {
		t.Fatalf("text = %q", got)
	}
}
