package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalSetScrollbackMax(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5\r\n6")
	term.SetScrollbackMaxRows(2)
	if got := term.ScrollbackLen(); got > 2 {
		t.Fatalf("history = %d", got)
	}
}

func TestTerminalSetScrollbackAlt(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.WriteString("\x1b[?1049h")
	term.SetScrollbackMaxRows(0)
	if got := term.ScrollbackLen(); got != 0 {
		t.Fatalf("history = %d", got)
	}
}
