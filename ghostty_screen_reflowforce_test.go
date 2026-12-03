package govt

import "testing"

func TestGhosttyScreenReflowForcedWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD2EFGH\r\n3IJKL")
	term.WriteString("\x1b[2;1H")
	term.Resize(7, 3)
	if got := ghosttyViewportText(term); got != "1ABCD2E\nFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 5 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyScreenReflowMultiUnwrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD2EFGH3IJKL")
	term.WriteString("\x1b[3;1H")
	term.Resize(15, 3)
	if got := ghosttyViewportText(term); got != "1ABCD2EFGH3IJKL" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 10 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyScreenReflowBasic(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 3, MaxScrollback: 5})
	term.WriteString("1ABC\r\n2DEF\r\n3ABC\r\n4DEF")
	term.WriteString("\x1b[3;1H")
	term.Resize(7, 3)
	if got := ghosttyScreenText(term, false); got != "1ABC\n2DEF\n3ABC\n4DEF" {
		t.Fatalf("screen = %q", got)
	}
	if c := term.Cursor(); c.X != 2 || c.Y != 2 {
		t.Fatalf("cursor = %+v", c)
	}
}
