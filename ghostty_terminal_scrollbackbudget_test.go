package govt

import "testing"

func TestGhosttyTerminalScrollbackBytesEnforced(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.SetScrollbackMaxBytes(3)
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5\r\n6\r\n7")
	if got := term.ScrollbackLen(); got > 3 {
		t.Fatalf("history = %d", got)
	}
}

func TestGhosttyTerminalScrollbackBytesZeroFuture(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.SetScrollbackMaxBytes(0)
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	if got := term.ScrollbackLen(); got != 0 {
		t.Fatalf("history = %d", got)
	}
}
