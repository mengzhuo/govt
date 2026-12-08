package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalDeleteLinesColumns(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC123\r\nDEF456\r\nGHI789")
	term.WriteString("\x1b[?69h\x1b[2;4s\x1b[2;2H\x1b[M")
	if got := screenText(term, true); got != "ABC123\nDHI756\nG   89" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteLinesColumnsTop(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC123\r\nDEF456\r\nGHI789")
	term.WriteString("\x1b[?69h\x1b[2;4s\x1b[1;2H\x1b[M")
	if got := screenText(term, true); got != "AEF423\nDHI756\nG   89" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteLinesColumnsHigh(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC123\r\nDEF456\r\nGHI789")
	term.WriteString("\x1b[?69h\x1b[2;4s\x1b[2;2H\x1b[100M")
	if got := screenText(term, true); got != "ABC123\nD   56\nG   89" {
		t.Fatalf("text = %q", got)
	}
}
