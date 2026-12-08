package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenClearActiveScrolled(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4MNOP")
	term.ScrollToRow(0)
	term.Screen().ClearRows(0, 2)
	if got := viewportText(term); got != "1ABCD" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenClearActiveScrolledBottom(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4MNOP")
	term.ScrollToRow(0)
	term.Screen().ClearRows(0, 2)
	term.ScrollToBottom()
	if got := viewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
}
