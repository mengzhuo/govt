package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenResizeCursorWrapped(t *testing.T) {
	term := New(Options{Cols: 50, Rows: 7})
	for i := 0; i < 30; i++ {
		term.WriteString("a")
	}
	term.Resize(25, 7)
	if c := term.Cursor(); c.X != 5 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestScreenResizeCursorEmpty(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("abc\x1b[6C")
	term.Resize(5, 3)
	if c := term.Cursor(); c.X != 4 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
}
