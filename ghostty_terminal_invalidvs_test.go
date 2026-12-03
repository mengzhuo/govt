package govt

import "testing"

func TestGhosttyTerminalInvalidVS16Mode2027(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027hx\uFE0F")
	if c := term.Cursor(); c.X != 1 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != 'x' || c.Wide || len(c.Combining) != 0 {
		t.Fatalf("cell = %+v", c)
	}
}

func TestGhosttyTerminalInvalidVS16SecondMode2027(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027hx\uFE0Fy")
	if c := term.Cursor(); c.X != 2 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(0, 0); c.Rune != 'x' || len(c.Combining) != 0 || c.Wide {
		t.Fatalf("x = %+v", c)
	}
	if c := term.Cell(1, 0); c.Rune != 'y' || len(c.Combining) != 0 || c.Wide {
		t.Fatalf("y = %+v", c)
	}
}

func TestGhosttyTerminalInvalidVS16Combining(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027hn\uFE0F\u0303")
	if c := term.Cursor(); c.X != 1 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != 'n' || c.Wide || len(c.Combining) != 1 || c.Combining[0] != 0x0303 {
		t.Fatalf("cell = %+v", c)
	}
}
