package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalScrollbackBytesEnforced(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.SetScrollbackMaxBytes(3)
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5\r\n6\r\n7")
	if got := term.ScrollbackLen(); got > 3 {
		t.Fatalf("history = %d", got)
	}
}

func TestTerminalScrollbackBytesZeroFuture(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.SetScrollbackMaxBytes(0)
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	if got := term.ScrollbackLen(); got != 0 {
		t.Fatalf("history = %d", got)
	}
}

func TestTerminalScrollbackBytesAlt(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.WriteString("\x1b[?1049h")
	term.SetScrollbackMaxBytes(2)
	if term.ScrollbackLen() > 2 {
		t.Fatalf("history = %d", term.ScrollbackLen())
	}
}

func TestTerminalScrollbackBytesAltRows(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.WriteString("\x1b[?1049h\x1b[HX")
	term.SetScrollbackMaxBytes(0)
	if got := viewportText(term); got != "X" {
		t.Fatalf("alt = %q", got)
	}
	if term.ScrollbackLen() != 0 {
		t.Fatalf("history = %d", term.ScrollbackLen())
	}
}
