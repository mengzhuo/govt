package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenResizeLessRowsNoHistory(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.WriteString("\x1b[1;1H")
	term.Resize(5, 1)
	if got := viewportText(term); got != "3IJKL" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 0 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestScreenResizeLessRowsMovingCursorPlain(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.WriteString("\x1b[3;2H")
	term.Resize(5, 1)
	if got := viewportText(term); got != "3IJKL" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 1 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}
