package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalFitzpatrickBase(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("👋🏿")
	if c := term.Cursor(); c.X != 2 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != '👋' || !c.Wide {
		t.Fatalf("cell = %+v", c)
	}
	found := false
	for _, r := range c.CombiningRunes() {
		if r == '🏿' {
			found = true
		}
	}
	if !found {
		t.Fatalf("modifier not combined: %+v", c.CombiningRunes())
	}
	if !term.Cell(1, 0).Cont {
		t.Fatalf("tail = %+v", term.Cell(1, 0))
	}
}

func TestTerminalFitzpatrickNonBase(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\"🏿\"")
	if c := term.Cursor(); c.X != 4 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(0, 0); c.Rune != '"' || c.Wide || c.CombiningLen() != 0 {
		t.Fatalf("quote = %+v", c)
	}
	if c := term.Cell(1, 0); c.Rune != '🏿' || !c.Wide || c.CombiningLen() != 0 {
		t.Fatalf("tone = %+v", c)
	}
	if !term.Cell(2, 0).Cont {
		t.Fatalf("tail = %+v", term.Cell(2, 0))
	}
}
