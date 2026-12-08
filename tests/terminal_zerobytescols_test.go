package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalScrollZeroBytesColumns(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10, MaxScrollback: 10})
	term.SetScrollbackMaxBytes(0)
	term.WriteString("ABC123\r\nDEF456\r\nGHI789")
	term.WriteString("\x1b[?69h\x1b[2;4s\x1b[2;2H\x1b[S")
	if got := screenText(term, true); got != "AEF423\nDHI756\nG   89" {
		t.Fatalf("text = %q", got)
	}
	if got := term.ScrollbackLen(); got != 0 {
		t.Fatalf("history = %d", got)
	}
}

func TestTerminalScrollZeroBytesDown(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10, MaxScrollback: 10})
	term.SetScrollbackMaxBytes(0)
	term.WriteString("ABC123\r\nDEF456\r\nGHI789")
	term.WriteString("\x1b[?69h\x1b[2;4s\x1b[2;2H\x1b[T")
	if got := screenText(term, true); got != "A   23\nDBC156\nGEF489\n HI7" {
		t.Fatalf("text = %q", got)
	}
}
