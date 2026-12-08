package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalPrintSliceSimple(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("hello")
	if c := term.Cursor(); c.X != 5 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := screenText(term, true); got != "hello" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalPrintSliceWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("abcdefghijkl")
	if got := screenText(term, true); got != "fghij\nkl" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 2 || c.PendingWrap {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestTerminalPrintSlicePending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("abcde")
	if c := term.Cursor(); c.X != 4 || !c.PendingWrap {
		t.Fatalf("cursor = %+v", c)
	}
	if got := screenText(term, true); got != "abcde" {
		t.Fatalf("text = %q", got)
	}
}
