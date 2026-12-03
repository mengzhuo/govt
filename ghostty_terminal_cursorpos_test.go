package govt

import "testing"

func TestGhosttyTerminalCursorPosWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[HX")
	if got := ghosttyScreenText(term, true); got != "XBCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorPosOffscreen(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[500;500HX")
	if got := ghosttyScreenText(term, true); got != "\n\n\n\n    X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorPosOrigin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[3;4r\x1b[?6h\x1b[HX")
	if got := ghosttyScreenText(term, true); got != "\n\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorPosOriginMargins(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[3;4r\x1b[?69h\x1b[3;5s\x1b[?6h\x1b[HX")
	if got := ghosttyScreenText(term, true); got != "\n\n  X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorPosOffScreen(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[100;100H")
	if c := term.Cursor(); c.X != 4 || c.Y != 4 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyTerminalCursorPosRegionLimit(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[2;4r\x1b[3;6s\x1b[?6h\x1b[100;100H")
	if c := term.Cursor(); c.X != 5 || c.Y != 3 {
		t.Fatalf("cursor = %+v", c)
	}
}
