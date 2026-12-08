package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenHistoryWideResize(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2, MaxScrollback: 10})
	term.WriteString("😀\r\n😀\r\n😀")
	term.ScrollToRow(0)
	if got := viewportText(term); got != "😀\n😀" {
		t.Fatalf("before = %q", got)
	}
	term.Resize(3, 2)
	if got := viewportText(term); got != "😀\n😀" {
		t.Fatalf("after = %q", got)
	}
}

func TestScreenHistoryWideNarrow(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2, MaxScrollback: 10})
	term.WriteString("😀\r\n😀\r\n😀")
	term.ScrollToRow(0)
	term.Resize(2, 2)
	if got := viewportText(term); got != "😀\n😀" {
		t.Fatalf("text = %q", got)
	}
}
