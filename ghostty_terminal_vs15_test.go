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

func TestGhosttyTerminalVS15Pending(t *testing.T) {
	term := New(Options{Cols: 4, Rows: 5})
	term.WriteString("\x1b[?2027h🍋☔\uFE0E")
	if c := term.Cursor(); c.X != 3 || c.Y != 0 || c.PendingWrap {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(2, 0); c.Rune != '☔' || c.Wide {
		t.Fatalf("cell = %+v", c)
	}
	if got := ghosttyScreenText(term, true); got != "🍋☔︎" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalVS15WrapDisabled(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027h\x1b[?7l\x1b[1;4H☔\x1b[?69h\x1b[1;4s\x1b[1;4H\uFE0E")
	if c := term.Cursor(); c.X != 3 || c.PendingWrap {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(3, 0); c.Wide || c.Rune != '☔' {
		t.Fatalf("base = %+v", c)
	}
}
