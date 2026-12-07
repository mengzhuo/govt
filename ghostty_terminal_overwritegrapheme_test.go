package govt

import "testing"

func TestGhosttyTerminalOverwriteGrapheme(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027h⛈\uFE0E\x1b[1;1HA")
	if c := term.Cell(0, 0); c.Rune != 'A' || c.Wide || c.CombiningLen() != 0 {
		t.Fatalf("cell = %+v", c)
	}
	if got := ghosttyScreenText(term, true); got != "A" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalOverwriteGraphemeFamily(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("\x1b[?2027h👨‍👩‍👧\x1b[1;1HX")
	if c := term.Cursor(); c.X != 1 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(0, 0); c.Rune != 'X' || c.Wide || c.CombiningLen() != 0 {
		t.Fatalf("cell = %+v", c)
	}
	if c := term.Cell(1, 0); c.Rune != 0 || c.Cont {
		t.Fatalf("tail = %+v", c)
	}
	if got := ghosttyScreenText(term, true); got != "X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCombiningNarrow(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027ho\u0300")
	if c := term.Cursor(); c.X != 1 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != 'o' || c.Wide || c.CombiningLen() != 1 || c.CombiningAt(0) != 0x0300 {
		t.Fatalf("cell = %+v", c)
	}
	if got := ghosttyScreenText(term, true); got != "ò" {
		t.Fatalf("text = %q", got)
	}
}
