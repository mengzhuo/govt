package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalReverseWrapBeforeLeft(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?7h\x1b[?45h\x1b[3;5r\x1b[DX")
	if got := screenText(term, true); got != "\n\nX" {
		t.Fatalf("text = %q", got)
	}
}
