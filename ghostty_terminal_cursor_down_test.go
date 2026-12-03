package govt

import "testing"

func TestGhosttyTerminalCursorDown(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\x1b[10BX")
	if got := ghosttyScreenText(term, true); got != "A\n\n\n\n X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorDownMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1;3rA\x1b[10BX")
	if got := ghosttyScreenText(term, true); got != "A\n\n X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorDownBelowMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1;3rA\x1b[4;1H\x1b[10BX")
	if got := ghosttyScreenText(term, true); got != "A\n\n\n\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorDownWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[BX")
	if got := ghosttyScreenText(term, true); got != "ABCDE\n    X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorRightWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[CX")
	if got := ghosttyScreenText(term, true); got != "ABCDX" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorRightEdge(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[100CX")
	if got := ghosttyScreenText(term, true); got != "    X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorRightMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[1;3s\x1b[100CX")
	if got := ghosttyScreenText(term, true); got != "  X" {
		t.Fatalf("text = %q", got)
	}
	term = New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[1;3s\x1b[1;4H\x1b[100CX")
	if got := ghosttyScreenText(term, true); got != "    X" {
		t.Fatalf("right of margin = %q", got)
	}
}

func TestGhosttyTerminalCursorRightLeftMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[1;3s\x1b[1;1H\x1b[100CX")
	if got := ghosttyScreenText(term, true); got != "  X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorRightRightMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[1;3s\x1b[1;5H\x1b[100CX")
	if got := ghosttyScreenText(term, true); got != "    X" {
		t.Fatalf("text = %q", got)
	}
}
