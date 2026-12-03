package govt

import "testing"

func TestGhosttyScreenRegionScrollDirty(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.ClearDirty()
	term.Screen().CursorScrollRegionUp(2)
	for y := 0; y < 3; y++ {
		if !term.IsDirty(y) {
			t.Fatalf("row %d clean", y)
		}
	}
}

func TestGhosttyScreenRegionScrollCursor(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.WriteString("\x1b[2;3H")
	term.Screen().CursorScrollRegionUp(2)
	if c := term.Cursor(); c.X != 2 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyScreenRegionScrollNoHistory(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().CursorScrollRegionUp(2)
	if got := term.ScrollbackLen(); got != 0 {
		t.Fatalf("history = %d", got)
	}
}
