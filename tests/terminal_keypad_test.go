package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalKeypadVS15(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027h#\uFE0E")
	if c := term.Cursor(); c.X != 1 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != '#' || c.Wide || c.CombiningLen() != 1 || c.CombiningAt(0) != 0xFE0E {
		t.Fatalf("cell = %+v", c)
	}
}

func TestTerminalKeypadVS16(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027h#\uFE0F")
	if c := term.Cursor(); c.X != 2 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != '#' || !c.Wide || c.CombiningLen() != 1 || c.CombiningAt(0) != 0xFE0F {
		t.Fatalf("cell = %+v", c)
	}
}
