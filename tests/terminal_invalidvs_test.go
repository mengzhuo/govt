package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInvalidVS16Mode2027(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027hx\uFE0F")
	if c := term.Cursor(); c.X != 1 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != 'x' || c.Wide || c.CombiningLen() != 0 {
		t.Fatalf("cell = %+v", c)
	}
}

func TestTerminalInvalidVS16SecondMode2027(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027hx\uFE0Fy")
	if c := term.Cursor(); c.X != 2 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(0, 0); c.Rune != 'x' || c.CombiningLen() != 0 || c.Wide {
		t.Fatalf("x = %+v", c)
	}
	if c := term.Cell(1, 0); c.Rune != 'y' || c.CombiningLen() != 0 || c.Wide {
		t.Fatalf("y = %+v", c)
	}
}

func TestTerminalInvalidVS16Combining(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027hn\uFE0F\u0303")
	if c := term.Cursor(); c.X != 1 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != 'n' || c.Wide || c.CombiningLen() != 1 || c.CombiningAt(0) != 0x0303 {
		t.Fatalf("cell = %+v", c)
	}
}
