package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInsertBlanksZero(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("AB")
	term.Screen().InsertChars(0)
	if got := screenText(term, true); got != "AB" {
		t.Fatalf("text = %q", got)
	}
}
