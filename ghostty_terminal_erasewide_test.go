package govt

import "testing"

func TestGhosttyTerminalEraseWideBoundary(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 1})
	term.WriteString("😀a😀b😀\x1b[1;2H\x1b[3X")
	if got := ghosttyScreenText(term, true); got != "     b😀" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseWideSplit(t *testing.T) {
	term := New(Options{Cols: 30, Rows: 1})
	term.WriteString("x食べて下さい\x1b[1;6H\x1b[4X")
	if got := ghosttyScreenText(term, true); got != "x食べ    さい" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseWideWrap(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 3})
	term.WriteString(".......😀abcde😀......")
	if got := ghosttyScreenText(term, true); got != ".......\n😀abcde\n😀......" {
		t.Fatalf("initial = %q", got)
	}
	term.WriteString("\x1b[2;2H\x1b[3X")
	if got := ghosttyScreenText(term, true); got != ".......\n    cde\n😀......" {
		t.Fatalf("erased = %q", got)
	}
}
