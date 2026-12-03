package govt

import "testing"

func TestGhosttyTerminalDeleteCharsDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\x1b[1;1H\x1b[P")
	if got := ghosttyScreenText(term, true); got != "BCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalDeleteCharsZeroEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\x1b[1;1H\x1b[0P")
	if got := ghosttyScreenText(term, true); got != "ABCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertLinesZeroEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3\x1b[1;1H\x1b[0L")
	if got := ghosttyScreenText(term, true); got != "1\n2\n3" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalDeleteLinesZeroEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3\x1b[1;1H\x1b[0M")
	if got := ghosttyScreenText(term, true); got != "1\n2\n3" {
		t.Fatalf("text = %q", got)
	}
}
