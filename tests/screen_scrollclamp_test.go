package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenScrollToRowClamp(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToRow(-100)
	if got := viewportText(term); got != "1\n2\n3" {
		t.Fatalf("top = %q", got)
	}
	term.ScrollToRow(100)
	if got := viewportText(term); got != "3\n4\n5" {
		t.Fatalf("bottom = %q", got)
	}
}

func TestScreenScrollToBottom(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToRow(0)
	term.ScrollToBottom()
	if got := viewportText(term); got != "3\n4\n5" {
		t.Fatalf("bottom = %q", got)
	}
}

func TestScreenScrollBottomAgain(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToBottom()
	term.ScrollToBottom()
	if got := viewportText(term); got != "3\n4\n5" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenScrollBottomNoHistory(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3")
	term.ScrollToBottom()
	if got := viewportText(term); got != "1\n2\n3" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenScrollToRowExact(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToRow(1)
	if got := viewportText(term); got != "2\n3\n4" {
		t.Fatalf("text = %q", got)
	}
}
