package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenResizeLessColsNoPull(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString("0Z\r\n1AAAA\r\n2BBBBXX\r\n3C")
	term.Resize(5, 3)
	if c := term.Cursor(); c.Y != 2 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := viewportText(term); got != "2BBBB\nXX\n3C" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenResizeStraddle(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1AAAA\r\n2BBBBXX\r\n3C\r\n4D")
	if got := viewportText(term); got != "XX\n3C\n4D" {
		t.Fatalf("before = %q", got)
	}
	term.Resize(10, 3)
	if c := term.Cursor(); c.Y != 2 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := viewportText(term); got != "2BBBBXX\n3C\n4D" {
		t.Fatalf("after = %q", got)
	}
}
