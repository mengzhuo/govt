package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func originTerm() *Terminal {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("\x1b[3;8r")
	term.WriteString("\x1b[?69h\x1b[4;9s")
	term.WriteString("\x1b[?6h")
	return term
}

// Ghostty: "Terminal: setCursorPos saturates overflowing origin offsets"
func TestTerminalOriginSaturate(t *testing.T) {
	term := originTerm()
	term.WriteString("\x1b[999;999H")
	if c := term.Cursor(); c.X != 8 || c.Y != 7 {
		t.Fatalf("cursor = %+v", c)
	}
}

// Ghostty: "Terminal: setCursorRow and setCursorCol in origin mode"
func TestTerminalOriginRowCol(t *testing.T) {
	term := originTerm()
	term.WriteString("\x1b[2;2H")
	term.WriteString("\x1b[1G")
	if c := term.Cursor(); c.X != 3 || c.Y != 3 {
		t.Fatalf("col = %+v", c)
	}
	term.WriteString("\x1b[1d")
	if c := term.Cursor(); c.X != 3 || c.Y != 2 {
		t.Fatalf("row = %+v", c)
	}
}

// Ghostty: "Terminal: cursorRowRelative and cursorColRelative in origin mode"
func TestTerminalOriginRelative(t *testing.T) {
	term := originTerm()
	term.WriteString("\x1b[2;2H")
	term.WriteString("\x1b[2C")
	if c := term.Cursor(); c.X != 6 || c.Y != 3 {
		t.Fatalf("col rel = %+v", c)
	}
	term.WriteString("\x1b[2B")
	if c := term.Cursor(); c.X != 6 || c.Y != 5 {
		t.Fatalf("row rel = %+v", c)
	}
	term.WriteString("\x1b[100C\x1b[100B")
	if c := term.Cursor(); c.X != 8 || c.Y != 7 {
		t.Fatalf("clamp = %+v", c)
	}
}
