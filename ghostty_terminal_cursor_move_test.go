package govt

import "testing"

func TestGhosttyTerminalCursorUp(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[3;1HA\x1b[10AX")
	if got := ghosttyScreenText(term, true); got != " X\n\nA" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorUpMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[2;4r\x1b[3;1HA\x1b[5AX")
	if got := ghosttyScreenText(term, true); got != "\n X\nA" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorUpAboveMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[3;5r\x1b[3;1HA\x1b[2;1H\x1b[10AX")
	if got := ghosttyScreenText(term, true); got != "X\n\nA" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorUpWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[AX")
	if got := ghosttyScreenText(term, true); got != "ABCDX" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorLeft(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("A\r\nB\x1b[100D")
	if got := ghosttyScreenText(term, true); got != "A\nB" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorLeftMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[3s\x1b[1;4H\x1b[100DX")
	if got := ghosttyScreenText(term, true); got != "  X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalBackspaceMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[3s\x1b[1;3H\bX")
	if got := ghosttyScreenText(term, true); got != "  X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorLeftPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[DX")
	if got := ghosttyScreenText(term, true); got != "ABCXE" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorLeftPendingLong(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[3DX")
	if got := ghosttyScreenText(term, true); got != "AXCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorLeftBeforeMargin(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[3;5s\x1b[1;1H\x1b[10D")
	if c := term.Cursor(); c.X != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyTerminalCursorLeftStopsMargin(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[3;5s\x1b[1;6H\x1b[10D")
	if c := term.Cursor(); c.X != 2 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyTerminalCursorLeftNoWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1;1H\x1b[10D")
	if c := term.Cursor(); c.X != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyTerminalCursorLeftPendingLonger(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[4DX")
	if got := ghosttyScreenText(term, true); got != "XBCDE" {
		t.Fatalf("text = %q", got)
	}
}
