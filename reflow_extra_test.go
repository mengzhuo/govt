package govt

import "testing"

func TestReflowAcrossScrollbackBoundary(t *testing.T) {
	term := New(Options{Cols: 4, Rows: 2, MaxScrollback: 10})
	feedTerm(term, "abcdef\r\n")
	if got := term.Screen().ScrollbackLine(0); got != "abcd" {
		t.Fatalf("scrollback = %q", got)
	}
	term.Resize(8, 2)
	wantLine(t, term, 0, "abcdef")
}
