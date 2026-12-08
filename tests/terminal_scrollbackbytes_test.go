package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalScrollbackMaxBytes(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5\r\n6")
	term.SetScrollbackMaxBytes(3)
	if got := term.ScrollbackLen(); got > 3 {
		t.Fatalf("history = %d", got)
	}
}

func TestTerminalScrollbackMaxBytesZero(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.SetScrollbackMaxBytes(0)
	if got := term.ScrollbackLen(); got != 0 {
		t.Fatalf("history = %d", got)
	}
}
