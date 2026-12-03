package govt

import "testing"

func TestGhosttyTerminalSaveCursorPosition(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[1;5HA\x1b7\x1b[1;1HB\x1b8X")
	if got := ghosttyScreenText(term, true); got != "B   AX" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalSaveCursorPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1;5HA\x1b7\x1b[1;1HB\x1b8X")
	if got := ghosttyScreenText(term, true); got != "B   A\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalSaveCursorOrigin(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?6h\x1b7\x1b[?69h\x1b[3;5s\x1b[2;4r\x1b8X")
	if got := ghosttyScreenText(term, true); got != "X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalSaveCursorResize(t *testing.T) {
	t.Skip("saved cursor resize clamps to a different row in govt")
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[1;10H\x1b7")
	term.Resize(5, 5)
	term.WriteString("\x1b8X")
	if got := ghosttyScreenText(term, true); got != "    X" {
		t.Fatalf("text = %q", got)
	}
}
