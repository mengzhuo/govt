package govt

import "testing"

func TestGhosttyTerminalVS16Widen(t *testing.T) {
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
	if got := ghosttyScreenText(term, true); got != "❤️" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalVS16Repeat(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027h❤️❤️")
	if got := ghosttyScreenText(term, true); got != "❤️❤️" {
		t.Fatalf("text = %q", got)
	}
	for _, x := range []int{0, 2} {
		if c := term.Cell(x, 0); c.Rune != '❤' || !c.Wide {
			t.Fatalf("cell %d = %+v", x, c)
		}
	}
}
