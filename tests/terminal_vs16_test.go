package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalVS16Widen(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027h❤️")
	if c := term.Cursor(); c.X != 2 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != '❤' || !c.Wide {
		t.Fatalf("cell = %+v", c)
	}
	if !term.Cell(1, 0).Cont {
		t.Fatalf("tail = %+v", term.Cell(1, 0))
	}
	if got := screenText(term, true); got != "❤️" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalVS16Repeat(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027h❤️❤️")
	if got := screenText(term, true); got != "❤️❤️" {
		t.Fatalf("text = %q", got)
	}
	for _, x := range []int{0, 2} {
		if c := term.Cell(x, 0); c.Rune != '❤' || !c.Wide {
			t.Fatalf("cell %d = %+v", x, c)
		}
	}
}

func TestTerminalVS16PendingWrap(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 5})
	term.WriteString("\x1b[?2027h\x1b[1;2H#\uFE0F")
	if c := term.Cursor(); c.X != 2 || c.Y != 0 || !c.PendingWrap {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(1, 0); c.Rune != '#' || !c.Wide {
		t.Fatalf("cell = %+v", c)
	}
	if !term.Cell(2, 0).Cont {
		t.Fatalf("tail = %+v", term.Cell(2, 0))
	}
}
