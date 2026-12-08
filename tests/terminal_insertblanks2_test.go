package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInsertBlanksRegion(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("\x1b[?69h\x1b[3;5s\x1b[1;3HABC\x1b[1;3H\x1b[2@X")
	if got := screenText(term, true); got != "  X A" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertBlanksOutside(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 10})
	term.WriteString("\x1b[?69h\x1b[3;5s\x1b[1;4HABC\x1b[2@")
	if term.Cursor().PendingWrap {
		t.Fatal("pending wrap not cleared")
	}
	term.WriteString("X")
	if got := screenText(term, true); got != "   ABX" {
		t.Fatalf("text = %q", got)
	}
}
