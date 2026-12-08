package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenResizePerfectSplit(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD2EFGH3IJKL")
	term.Resize(10, 3)
	if got := viewportText(term); got != "1ABCD2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenResizeReflowCursor(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD2EFGH\r\n3IJKL")
	term.WriteString("\x1b[2;1H")
	term.Resize(10, 3)
	if got := viewportText(term); got != "1ABCD2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 5 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestScreenResizeReflowNewline(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD2EFGH\r\n3IJKL")
	term.WriteString("\x1b[3;1H")
	term.Resize(10, 3)
	if got := viewportText(term); got != "1ABCD2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
	c := term.Cursor()
	if term.Cell(c.X, c.Y).Rune != '3' {
		t.Fatalf("cursor cell = %+v at %+v", term.Cell(c.X, c.Y), c)
	}
}
