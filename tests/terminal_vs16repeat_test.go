package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalVS16Repeated(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027h❤️❤️")
	if got := screenText(term, true); got != "❤️❤️" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 4 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	for _, x := range []int{0, 2} {
		c := term.Cell(x, 0)
		if c.Rune != '❤' || !c.Wide || c.CombiningLen() != 1 || c.CombiningAt(0) != 0xFE0F {
			t.Fatalf("cell %d = %+v", x, c)
		}
		if !term.Cell(x+1, 0).Cont {
			t.Fatalf("tail %d = %+v", x+1, term.Cell(x+1, 0))
		}
	}
}
