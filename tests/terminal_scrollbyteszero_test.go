package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalScrollZeroBytes(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5, MaxScrollback: 10})
	term.SetScrollbackMaxBytes(0)
	term.WriteString("AAAAA\r\nBBBBB\r\nCCCCC\x1b[S")
	if got := viewportText(term); got != "BBBBB\nCCCCC" {
		t.Fatalf("text = %q", got)
	}
	term.ScrollToRow(0)
	if got := viewportText(term); got != "BBBBB\nCCCCC" {
		t.Fatalf("top = %q", got)
	}
}

func TestTerminalScrollZeroBytesMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5, MaxScrollback: 10})
	term.SetScrollbackMaxBytes(0)
	term.WriteString("AAAAA\r\nBBBBB\r\nCCCCC\r\nDDDDD\r\nEEEEE")
	term.WriteString("\x1b[2;4r\x1b[S")
	if got := term.ScrollbackLen(); got != 0 {
		t.Fatalf("history = %d", got)
	}
}
