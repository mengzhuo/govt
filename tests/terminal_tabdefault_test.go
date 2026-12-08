package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalTabForwardDefault(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 3})
	term.WriteString("\x1b[IX")
	if c := term.Cursor(); c.X != 9 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := screenText(term, true); got != "        X" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalTabBackwardDefault(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 3})
	term.WriteString("\x1b[9G\x1b[ZX")
	if c := term.Cursor(); c.X != 1 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := screenText(term, true); got != "X" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalTabForwardCount(t *testing.T) {
	term := New(Options{Cols: 30, Rows: 3})
	term.WriteString("\x1b[2IX")
	if c := term.Cursor(); c.X != 17 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := screenText(term, true); got != "                X" {
		t.Fatalf("text = %q", got)
	}
}
