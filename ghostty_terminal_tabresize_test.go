package govt

import "testing"

func TestGhosttyTerminalTabsResize(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("\x1b[1;6H\x1bH")
	term.Resize(20, 3)
	term.WriteString("\x1b[1;1H\tX")
	if c := term.Cursor(); c.X != 6 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := ghosttyScreenText(term, true); got != "     X" {
		t.Fatalf("text = %q", got)
	}
}
