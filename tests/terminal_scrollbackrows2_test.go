package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalScrollbackRowsFuture(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.SetScrollbackMaxRows(2)
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5\r\n6\r\n7")
	if got := term.ScrollbackLen(); got > 2 {
		t.Fatalf("history = %d", got)
	}
}

func TestTerminalScrollbackPrimaryOnly(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.WriteString("\x1b[?1049h")
	term.SetScrollbackMaxRows(0)
	term.WriteString("\x1b[?1049l")
	if got := term.ScrollbackLen(); got != 0 {
		t.Fatalf("history = %d", got)
	}
}

func TestTerminalScrollbackRowsZero(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.SetScrollbackMaxRows(0)
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	if got := term.ScrollbackLen(); got != 0 {
		t.Fatalf("history = %d", got)
	}
}
