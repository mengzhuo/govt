package govt

import "testing"

func TestReflowShrinkWidth(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 4, MaxScrollback: 100})
	feedTerm(term, "abcdefghij")
	term.Resize(5, 4)
	wantLine(t, term, 0, "abcde")
	wantLine(t, term, 1, "fghij")
	wantCursor(t, term, 4, 1)
}

func TestReflowGrowWidth(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 4, MaxScrollback: 100})
	feedTerm(term, "abcdef")
	term.Resize(10, 4)
	wantLine(t, term, 0, "abcdef")
	wantCursor(t, term, 6, 0)
}

func TestReflowKeepsHistory(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 2, MaxScrollback: 100})
	feedTerm(term, "aaa\r\nbbb\r\nccc")
	if got := term.Screen().ScrollbackLine(0); got != "aaa" {
		t.Fatalf("scrollback = %q", got)
	}
	term.Resize(4, 2)
	if got := term.Screen().ScrollbackLine(0); got != "aaa" {
		t.Fatalf("after reflow scrollback = %q", got)
	}
	wantLine(t, term, 0, "bbb")
	wantLine(t, term, 1, "ccc")
}

func TestReflowDisabled(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 3, DisableReflow: true})
	feedTerm(term, "abcdef")
	term.Resize(3, 3)
	wantLine(t, term, 0, "abc")
}

func TestReflowWideChars(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 3, MaxScrollback: 100})
	feedTerm(term, "你你你")
	term.Resize(4, 3)
	wantLine(t, term, 0, "你你")
	wantLine(t, term, 1, "你")
}
