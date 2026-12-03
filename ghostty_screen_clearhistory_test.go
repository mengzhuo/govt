package govt

import "testing"

// Ghostty: "Screen: clear history with no history"
func TestGhosttyScreenClearHistoryEmpty(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 3})
	term.WriteString("4ABCD\r\n5EFGH\r\n6IJKL")
	term.WriteString("\x1b[3J")
	if got := ghosttyViewportText(term); got != "4ABCD\n5EFGH\n6IJKL" {
		t.Fatalf("viewport = %q", got)
	}
	if got := ghosttyScreenText(term, false); got != "4ABCD\n5EFGH\n6IJKL" {
		t.Fatalf("screen = %q", got)
	}
}

// Ghostty: "Screen: clear history"
func TestGhosttyScreenClearHistory(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 3})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4ABCD\r\n5EFGH\r\n6IJKL")
	term.ScrollToRow(0)
	if got := ghosttyViewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("top = %q", got)
	}
	term.WriteString("\x1b[3J")
	if got := ghosttyViewportText(term); got != "4ABCD\n5EFGH\n6IJKL" {
		t.Fatalf("viewport after = %q", got)
	}
	if got := ghosttyScreenText(term, false); got != "4ABCD\n5EFGH\n6IJKL" {
		t.Fatalf("screen after = %q", got)
	}
}

// Ghostty: "Screen: clear above cursor"
func TestGhosttyScreenClearAboveCursor(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10, MaxScrollback: 3})
	term.WriteString("4ABCD\r\n5EFGH\r\n6IJKL")
	term.Screen().ClearRows(0, term.Cursor().Y-1)
	if got := ghosttyViewportText(term); got != "\n\n6IJKL" {
		t.Fatalf("viewport = %q", got)
	}
	if c := term.Cursor(); c.X != 5 || c.Y != 2 {
		t.Fatalf("cursor = %+v", c)
	}
}

// Ghostty: "Screen: clear above cursor with history"
func TestGhosttyScreenClearAboveCursorHistory(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 3})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n")
	term.WriteString("4ABCD\r\n5EFGH\r\n6IJKL")
	term.Screen().ClearRows(0, term.Cursor().Y-1)
	if got := ghosttyViewportText(term); got != "\n\n6IJKL" {
		t.Fatalf("viewport = %q", got)
	}
	if got := ghosttyScreenText(term, false); got != "1ABCD\n2EFGH\n3IJKL\n\n\n6IJKL" {
		t.Fatalf("screen = %q", got)
	}
	if c := term.Cursor(); c.X != 5 || c.Y != 2 {
		t.Fatalf("cursor = %+v", c)
	}
}
