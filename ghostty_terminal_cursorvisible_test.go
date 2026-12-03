package govt

import "testing"

func TestGhosttyTerminalCursorVisible(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l")
	if term.Cursor().Visible {
		t.Fatal("cursor visible")
	}
	term.WriteString("\x1b[?25h")
	if !term.Cursor().Visible {
		t.Fatal("cursor hidden")
	}
}

func TestGhosttyTerminalCursorVisibleSave(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b7\x1b[?25h\x1b8")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after restore")
	}
}
