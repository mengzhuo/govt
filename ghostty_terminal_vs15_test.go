package govt

import "testing"

func TestGhosttyTerminalVS15MakeNarrow(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027h☔︎")
	if c := term.Cursor(); c.X != 1 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != '☔' || c.Wide || c.Cont {
		t.Fatalf("cell = %+v", c)
	}
	if got := ghosttyScreenText(term, true); got != "☔︎" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalVS15AlreadyNarrow(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027h⛈︎")
	if c := term.Cursor(); c.X != 1 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	c := term.Cell(0, 0)
	if c.Rune != '⛈' || c.Wide {
		t.Fatalf("cell = %+v", c)
	}
	if got := ghosttyScreenText(term, true); got != "⛈︎" {
		t.Fatalf("text = %q", got)
	}
}
