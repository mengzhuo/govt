package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalEraseCompleteCursor(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\x1b[2;2H")
	cursor := term.Cursor()
	term.WriteString("\x1b[2J")
	if c := term.Cursor(); c.X != cursor.X || c.Y != cursor.Y {
		t.Fatalf("cursor = %+v want %+v", c, cursor)
	}
	if got := viewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseScrollHistory(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	if term.ScrollbackLen() == 0 {
		t.Fatal("expected history")
	}
	term.WriteString("\x1b[3J")
	if term.ScrollbackLen() != 0 {
		t.Fatalf("history = %d", term.ScrollbackLen())
	}
	if got := viewportText(term); got != "3\n4\n5" {
		t.Fatalf("text = %q", got)
	}
}
