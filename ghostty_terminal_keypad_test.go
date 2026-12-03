package govt

import "testing"

func TestGhosttyTerminalKeypadVS15(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027h#\uFE0E")
	if c := term.Cursor(); c.X != 1 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != '#' || c.Wide || len(c.Combining) != 1 || c.Combining[0] != 0xFE0E {
		t.Fatalf("cell = %+v", c)
	}
}

func TestGhosttyTerminalKeypadVS16(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027h#\uFE0F")
	if c := term.Cursor(); c.X != 2 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != '#' || !c.Wide || len(c.Combining) != 1 || c.Combining[0] != 0xFE0F {
		t.Fatalf("cell = %+v", c)
	}
}
