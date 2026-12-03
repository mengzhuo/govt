package govt

import "testing"

func TestGhosttyScreenResizeGrowShrink(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1ABC")
	term.Resize(5, 10)
	if got := ghosttyViewportText(term); got != "1ABC" {
		t.Fatalf("grow = %q", got)
	}
	term.Resize(5, 3)
	if got := ghosttyViewportText(term); got != "1ABC" {
		t.Fatalf("shrink = %q", got)
	}
	term.Resize(5, 10)
	if got := ghosttyViewportText(term); got != "1ABC" {
		t.Fatalf("grow2 = %q", got)
	}
}

func TestGhosttyScreenResizeRowsColsWrap(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 4, MaxScrollback: -1})
	term.WriteString("1A2B\r\n3C4D")
	if got := ghosttyViewportText(term); got != "1A\n2B\n3C\n4D" {
		t.Fatalf("initial = %q", got)
	}
	term.Resize(5, 10)
	if got := ghosttyViewportText(term); got != "1A2B\n3C4D" {
		t.Fatalf("text = %q", got)
	}
	c := term.Cursor()
	if c.X != 4 || c.Y != 1 || c.PendingWrap {
		t.Fatalf("cursor = %+v", c)
	}
}
