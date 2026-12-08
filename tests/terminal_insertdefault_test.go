package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInsertCharsDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\x1b[1;1H\x1b[@")
	if got := screenText(term, true); got != " ABCD" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertLinesDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3\x1b[1;1H\x1b[L")
	if got := screenText(term, true); got != "\n1\n2" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseLineDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("ABC\r\nDEF\x1b[1;2H\x1b[K")
	if got := screenText(term, true); got != "A\nDEF" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseDisplayDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("ABC\r\nDEF\x1b[1;2H\x1b[J")
	if got := screenText(term, true); got != "A" {
		t.Fatalf("text = %q", got)
	}
}
