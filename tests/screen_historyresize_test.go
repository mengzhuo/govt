package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenScrollbackResize(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	before := term.ScrollbackLen()
	term.Resize(6, 3)
	if got := term.ScrollbackLen(); got != before {
		t.Fatalf("history = %d want %d", got, before)
	}
	term.ScrollToRow(0)
	if got := viewportText(term); got != "1\n2\n3" {
		t.Fatalf("top = %q", got)
	}
}

func TestScreenScrollbackResizeNarrow(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.Resize(3, 3)
	term.ScrollToRow(0)
	if got := viewportText(term); got != "1\n2\n3" {
		t.Fatalf("top = %q", got)
	}
}
