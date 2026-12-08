package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenResizeLessRowsNoScrollback(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1, DisableReflow: true})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.WriteString("\x1b[H")
	term.Resize(5, 1)
	if c := term.Cursor(); c.X != 0 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := viewportText(term); got != "3IJKL" {
		t.Fatalf("viewport = %q", got)
	}
	if got := screenText(term, false); got != "3IJKL" {
		t.Fatalf("screen = %q", got)
	}
}

func TestScreenResizeLessRowsMovingCursor(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1, DisableReflow: true})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.WriteString("\x1b[3;2H")
	term.Resize(5, 1)
	if c := term.Cursor(); c.X != 1 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := viewportText(term); got != "3IJKL" {
		t.Fatalf("viewport = %q", got)
	}
}

func TestScreenResizeLessRowsEmptyScrollback(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10, DisableReflow: true})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.Resize(5, 1)
	if got := screenText(term, false); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("screen = %q", got)
	}
	if got := viewportText(term); got != "3IJKL" {
		t.Fatalf("viewport = %q", got)
	}
}

func TestScreenResizeLessRowsPopulatedScrollback(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 5, DisableReflow: true})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4ABCD\r\n5EFGH")
	if got := viewportText(term); got != "3IJKL\n4ABCD\n5EFGH" {
		t.Fatalf("before = %q", got)
	}
	term.Resize(5, 1)
	if got := screenText(term, false); got != "1ABCD\n2EFGH\n3IJKL\n4ABCD\n5EFGH" {
		t.Fatalf("screen = %q", got)
	}
	if got := viewportText(term); got != "5EFGH" {
		t.Fatalf("viewport = %q", got)
	}
}

func TestScreenResizeLessRowsFullScrollback(t *testing.T) {
	term := New(Options{Cols: 7, Rows: 3, MaxScrollback: 10})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4ABCD\r\n5EFGH")
	term.Resize(7, 2)
	if got := viewportText(term); got != "4ABCD\n5EFGH" {
		t.Fatalf("viewport = %q", got)
	}
}
