package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalDeleteCharsDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\x1b[1;1H\x1b[P")
	if got := screenText(term, true); got != "BCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteCharsZeroEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\x1b[1;1H\x1b[0P")
	if got := screenText(term, true); got != "ABCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertLinesZeroEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3\x1b[1;1H\x1b[0L")
	if got := screenText(term, true); got != "1\n2\n3" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteLinesZeroEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3\x1b[1;1H\x1b[0M")
	if got := screenText(term, true); got != "1\n2\n3" {
		t.Fatalf("text = %q", got)
	}
}
