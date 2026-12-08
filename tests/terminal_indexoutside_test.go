package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalIndexOutsideRegion(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("\x1b[3;5r\x1bD")
	if c := term.Cursor(); c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestTerminalIndexBelowRegion(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("\x1b[2;3r\x1b[5;1HA\x1bDB")
	if got := screenText(term, true); got != "\n\n\n\nAB" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalIndexTop(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\x1bDX")
	if got := screenText(term, true); got != "A\n X" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalIndexInsideRegion(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[2;4rA\x1bDX")
	if got := screenText(term, true); got != "A\n X" {
		t.Fatalf("text = %q", got)
	}
}
