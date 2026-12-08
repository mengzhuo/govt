package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInsertLinesZeroDirect(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\x1b[2;1H")
	term.Screen().InsertLines(0)
	if got := screenText(term, true); got != "ABC" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteLinesZeroDirect(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\x1b[2;1H")
	term.Screen().DeleteLines(0)
	if got := screenText(term, true); got != "ABC" {
		t.Fatalf("text = %q", got)
	}
}
