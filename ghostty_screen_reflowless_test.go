package govt

import "testing"

func TestGhosttyScreenReflowLessCols(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 1})
	term.WriteString("1ABCD\x1b[1;5H")
	term.Resize(3, 3)
	if got := ghosttyViewportText(term); got != "1AB\nCD" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 1 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyScreenReflowPreviouslyWrapped(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("3IJKL4ABCD5EFGH")
	if got := ghosttyScreenText(term, false); got != "3IJKL\n4ABCD\n5EFGH" {
		t.Fatalf("initial = %q", got)
	}
	term.Resize(3, 3)
	if got := ghosttyScreenText(term, false); got != "ABC\nD5E\nFGH" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenReflowScrollback(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 5})
	term.WriteString("1A\r\n2B\r\n3C\r\n4D\r\n5E")
	term.WriteString("\x1b[3;2H")
	term.Resize(3, 3)
	if got := ghosttyViewportText(term); got != "3C\n4D\n5E" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 1 || c.Y != 2 {
		t.Fatalf("cursor = %+v", c)
	}
}
