package govt

import "testing"

func TestGhosttyScreenCursorDownStyle(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1m\x1b[5;1H\x1b[0mX\x1b[3;1H")
	if c := term.Cell(0, 4); c.Rune != 'X' || c.Style.Has(AttrBold) {
		t.Fatalf("cell = %+v", c)
	}
}

func TestGhosttyScreenCursorUpStyle(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1m\x1b[2;1H\x1b[0mX\x1b[5;1H")
	if c := term.Cell(0, 1); c.Rune != 'X' || c.Style.Has(AttrBold) {
		t.Fatalf("cell = %+v", c)
	}
}

func TestGhosttyScreenCursorAbsoluteStyle(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1m\x1b[3;3H\x1b[0mX\x1b[1;1H")
	if c := term.Cell(2, 2); c.Rune != 'X' || c.Style.Has(AttrBold) {
		t.Fatalf("cell = %+v", c)
	}
}
