package govt

import "testing"

func TestGhosttyTerminalCapsGrapheme(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 2})
	term.WriteString("\x1b[?2027lA")
	for i := 0; i < maxGraphemeLen*4; i++ {
		term.WriteString("\u0301")
	}
	c := term.Cell(0, 0)
	if c.Rune != 'A' || len(c.Combining) != maxGraphemeLen {
		t.Fatalf("cell = %+v", c)
	}
	if cur := term.Cursor(); cur.X != 1 {
		t.Fatalf("cursor = %+v", cur)
	}
}

func TestGhosttyTerminalVeryLongLine(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	for i := 0; i < 1000; i++ {
		term.WriteString("x")
	}
	if got := ghosttyViewportText(term); len(got) == 0 {
		t.Fatal("empty viewport")
	}
}
