package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenScrollViewportStable(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 3})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToRow(1)
	before := viewportText(term)
	term.WriteString("\x1b[S")
	after := viewportText(term)
	if before != after {
		t.Fatalf("before=%q after=%q", before, after)
	}
}

func TestScreenViewportPruned(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 5})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToRow(0)
	term.Screen().ScrollClear()
	term.ScrollToBottom()
	if got := viewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
}
