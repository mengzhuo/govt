package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalEraseCharsZero(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\x1b[1;1H\x1b[0X")
	if got := screenText(term, true); got != "ABCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseCharsDefault(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\x1b[1;1H\x1b[X")
	if got := screenText(term, true); got != " BCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertCharsZeroEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\x1b[1;1H\x1b[0@")
	if got := screenText(term, true); got != "ABCDE" {
		t.Fatalf("text = %q", got)
	}
}
