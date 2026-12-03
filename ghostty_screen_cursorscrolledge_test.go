package govt

import "testing"

func TestGhosttyScreenCursorScrollRegionUpEdge(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().CursorScrollRegionUp(100)
	if got := ghosttyViewportText(term); got != "2\n3" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenCursorScrollRegionUpNoop(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().CursorScrollRegionUp(0)
	if got := ghosttyViewportText(term); got != "1\n2\n3" {
		t.Fatalf("text = %q", got)
	}
}
