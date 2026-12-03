package govt

import "testing"

func TestGhosttyScreenResizeLessColsNoPull(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString("0Z\r\n1AAAA\r\n2BBBBXX\r\n3C")
	term.Resize(5, 3)
	if c := term.Cursor(); c.Y != 2 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := ghosttyViewportText(term); got != "2BBBB\nXX\n3C" {
		t.Fatalf("text = %q", got)
	}
}
