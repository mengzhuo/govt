package govt

import "testing"

func TestGhosttyTerminalDeleteWideBoundary(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 1})
	term.WriteString("😀a😀b😀\x1b[1;2H\x1b[3P")
	if got := ghosttyScreenText(term, true); got != "  b😀" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalDeleteWideWrapBoundary(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 3})
	term.WriteString(".......😀abcde😀......")
	if got := ghosttyScreenText(term, true); got != ".......\n😀abcde\n😀......" {
		t.Fatalf("initial = %q", got)
	}
	term.WriteString("\x1b[2;2H\x1b[3P")
	if got := ghosttyScreenText(term, true); got != ".......\n cde\n😀......" {
		t.Fatalf("after = %q", got)
	}
}
