package govt

import "testing"

func TestGhosttyScreenHistoryWideResize(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2, MaxScrollback: 10})
	term.WriteString("😀\r\n😀\r\n😀")
	term.ScrollToRow(0)
	if got := ghosttyViewportText(term); got != "😀\n😀" {
		t.Fatalf("before = %q", got)
	}
	term.Resize(3, 2)
	if got := ghosttyViewportText(term); got != "😀\n😀" {
		t.Fatalf("after = %q", got)
	}
}

func TestGhosttyScreenHistoryWideNarrow(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2, MaxScrollback: 10})
	term.WriteString("😀\r\n😀\r\n😀")
	term.ScrollToRow(0)
	term.Resize(2, 2)
	if got := ghosttyViewportText(term); got != "😀\n😀" {
		t.Fatalf("text = %q", got)
	}
}
