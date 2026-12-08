package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenResizeLessRowsScrollback(t *testing.T) {
	term := New(Options{Cols: 7, Rows: 3, MaxScrollback: 2})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4ABCD\r\n5EFGH")
	term.Resize(7, 2)
	if got := viewportText(term); got != "4ABCD\n5EFGH" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenResizeLessRowsTrailing(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 5})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5\r\n6\r\n7\r\n8")
	term.Screen().ScrollClear()
	term.Screen().SetCursor(0, 0)
	term.WriteString("A\r\nB")
	cursor := term.Cursor()
	term.Resize(5, 2)
	if c := term.Cursor(); c.X != cursor.X || c.Y != cursor.Y {
		t.Fatalf("cursor = %+v want %+v", c, cursor)
	}
	if got := viewportText(term); got != "A\nB" {
		t.Fatalf("text = %q", got)
	}
}
