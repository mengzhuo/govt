package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenScrollbackMultiDelta(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4ABCD\r\n5EFGH\r\n6IJKL")
	term.ScrollToRow(0)
	if got := viewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("top = %q", got)
	}
	term.ScrollBy(-5)
	if got := viewportText(term); got != "4ABCD\n5EFGH\n6IJKL" {
		t.Fatalf("bottom = %q", got)
	}
}
