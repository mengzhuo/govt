package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalDeleteCharsZero(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[1;2H")
	term.Screen().DeleteChars(0)
	if got := screenText(term, true); got != "ABCDE" {
		t.Fatalf("text = %q", got)
	}
}
