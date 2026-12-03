package govt

import "testing"

func TestGhosttyTerminalEraseWideWrapBoundary(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 3})
	term.WriteString(".......😀abcde😀......")
	if got := ghosttyScreenText(term, true); got != ".......\n😀abcde\n😀......" {
		t.Fatalf("before = %q", got)
	}
	term.WriteString("\x1b[2;2H\x1b[3X")
	if got := ghosttyScreenText(term, true); got != ".......\n    cde\n😀......" {
		t.Fatalf("after = %q", got)
	}
}
