package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInsertBlanksLarge(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	scr := term.Screen()
	scr.SetScrollMargins(2, 4)
	scr.SetCursor(2, 0)
	scr.InsertChars(140)
	term.WriteString("X")
	if got := screenText(term, true); got != "  X" {
		t.Fatalf("text = %q", got)
	}
}
