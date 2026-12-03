package govt

import "testing"

func TestGhosttyTerminalSkinToneWidensBase(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027h☝🏿")
	if c := term.Cursor(); c.X != 2 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != '☝' || !c.Wide {
		t.Fatalf("cell = %+v", c)
	}
	if len(c.Combining) != 1 || c.Combining[0] != '🏿' {
		t.Fatalf("combining = %+v", c.Combining)
	}
}

func TestGhosttyTerminalSkinToneNextValid(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("[?2027h👋🏿")
	if c := term.Cursor(); c.X != 2 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != '👋' || !c.Wide || len(c.Combining) != 1 || c.Combining[0] != '🏿' {
		t.Fatalf("cell = %+v", c)
	}
}
