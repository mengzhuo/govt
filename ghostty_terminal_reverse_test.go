package govt

import "testing"

func TestGhosttyTerminalReverseIndex(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("A\r\nB\r\nC\x1bMD")
	if got := ghosttyScreenText(term, true); got != "A\nBD\nC" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalReverseIndexTop(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\x1b[2;1HB\x1b[3;1HC\x1b[1;1H\x1bMX")
	if got := ghosttyScreenText(term, true); got != "X\nA\nB\nC" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalReverseIndexNotTop(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\x1b[2;1HB\x1b[3;1HC\x1b[2;1H\x1bMX")
	if got := ghosttyScreenText(term, true); got != "X\nB\nC" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalReverseIndexOutside(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\x1b[2;1HB\x1b[3;1HC")
	term.WriteString("\x1b[2;3r\x1b[1;1H\x1bM")
	if got := ghosttyScreenText(term, true); got != "A\nB\nC" {
		t.Fatalf("text = %q", got)
	}
}
