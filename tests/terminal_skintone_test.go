package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalSkinToneWidensBase(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027h☝🏿")
	if c := term.Cursor(); c.X != 2 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != '☝' || !c.Wide {
		t.Fatalf("cell = %+v", c)
	}
	if c.CombiningLen() != 1 || c.CombiningAt(0) != '🏿' {
		t.Fatalf("combining = %+v", c.CombiningRunes())
	}
}

func TestTerminalSkinToneNextValid(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("[?2027h👋🏿")
	if c := term.Cursor(); c.X != 2 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != '👋' || !c.Wide || c.CombiningLen() != 1 || c.CombiningAt(0) != '🏿' {
		t.Fatalf("cell = %+v", c)
	}
}
