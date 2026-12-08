package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInsertLinesLeftMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI")
	term.WriteString("\x1b[?69h\x1b[2;5s\x1b[1;2H\x1b[L")
	if got := screenText(term, true); got != "A\nDBC\nGEF\n HI" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertLinesBothMargins(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI")
	term.WriteString("\x1b[?69h\x1b[1;2s\x1b[1;2H\x1b[L")
	if got := screenText(term, true); got != "  C\nABF\nDEI\nGH" {
		t.Fatalf("text = %q", got)
	}
}
