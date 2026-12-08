package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalDECALNMargins(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 3})
	term.WriteString("\x1b[?6h\x1b[2;3r\x1b#8\x1b[T")
	if got := screenText(term, true); got != "\nEEE\nEEE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDECALNProtected(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 3})
	term.SetProtectedMode(ProtectedISO)
	term.WriteString("👨‍👩‍👧#8")
	if c := term.Cursor(); c.X != 0 || c.Y != 0 || !term.Screen().Cursor().Protected {
		t.Fatalf("cursor = %+v", c)
	}
	if got := screenText(term, true); got != "EEE\nEEE\nEEE" {
		t.Fatalf("text = %q", got)
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			if term.Cell(x, y).CombiningLen() != 0 {
				t.Fatalf("grapheme remains at %d,%d", x, y)
			}
		}
	}
}
