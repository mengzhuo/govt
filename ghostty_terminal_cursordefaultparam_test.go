package govt

import "testing"

func TestGhosttyTerminalCursorRightDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[1;1H\x1b[CX")
	if got := ghosttyScreenText(term, true); got != " X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorLeftDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[1;3H\x1b[DX")
	if got := ghosttyScreenText(term, true); got != " X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorDownDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[1;1H\x1b[BX")
	if got := ghosttyScreenText(term, true); got != "\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorUpDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[3;1H\x1b[AX")
	if got := ghosttyScreenText(term, true); got != "\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorPosDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[3;3H\x1b[HX")
	if got := ghosttyScreenText(term, true); got != "X" {
		t.Fatalf("text = %q", got)
	}
}
