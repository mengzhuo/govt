package govt

import "testing"

func TestGhosttyScreenResizeMoreRowsNoHistory(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	cursor := term.Cursor()
	term.Resize(5, 10)
	if c := term.Cursor(); c.X != cursor.X || c.Y != cursor.Y {
		t.Fatalf("cursor = %+v want %+v", c, cursor)
	}
	if got := ghosttyViewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenResizeMoreRowsWrapped(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 3, MaxScrollback: 3})
	term.WriteString("1A2B\r\n3C4E\r\n5F6G")
	term.Resize(2, 10)
	if got := ghosttyViewportText(term); got != "1A\n2B\n3C\n4E\n5F\n6G" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenResizeMoreRowsCursorEnd(t *testing.T) {
	term := New(Options{Cols: 7, Rows: 3, MaxScrollback: 2})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4ABCD\r\n5EFGH")
	term.Resize(7, 10)
	if got := ghosttyViewportText(term); got != "1ABCD\n2EFGH\n3IJKL\n4ABCD\n5EFGH" {
		t.Fatalf("text = %q", got)
	}
}
