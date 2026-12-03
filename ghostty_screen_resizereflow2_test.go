package govt

import "testing"

func TestGhosttyScreenResizePerfectSplit(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD2EFGH3IJKL")
	term.Resize(10, 3)
	if got := ghosttyViewportText(term); got != "1ABCD2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenResizeReflowCursor(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD2EFGH\r\n3IJKL")
	term.WriteString("\x1b[2;1H")
	term.Resize(10, 3)
	if got := ghosttyViewportText(term); got != "1ABCD2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 5 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyScreenResizeReflowNewline(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD2EFGH\r\n3IJKL")
	term.WriteString("\x1b[3;1H")
	term.Resize(10, 3)
	if got := ghosttyViewportText(term); got != "1ABCD2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
	c := term.Cursor()
	if term.Cell(c.X, c.Y).Rune != '3' {
		t.Fatalf("cursor cell = %+v at %+v", term.Cell(c.X, c.Y), c)
	}
}
