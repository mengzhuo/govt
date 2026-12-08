package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenResizeMoreColsPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1, DisableReflow: true})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	cursor := term.Cursor()
	term.Resize(10, 3)
	c := term.Cursor()
	if c.PendingWrap || c.X != cursor.X+1 || c.Y != cursor.Y {
		t.Fatalf("cursor = %+v want x=%d y=%d", c, cursor.X+1, cursor.Y)
	}
	if got := viewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
}
