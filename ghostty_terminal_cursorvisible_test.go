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

func TestGhosttyTerminalCursorVisibleReset(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l")
	term.Reset()
	if !term.Cursor().Visible {
		t.Fatal("cursor hidden after reset")
	}
}

func TestGhosttyTerminalCursorVisibleAlt(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[?1049h\x1b[?1049l")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after alt")
	}
}

func TestGhosttyTerminalCursorVisibleAlt47(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[?47h\x1b[?25h\x1b[?47l")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after 47")
	}
}

func TestGhosttyTerminalCursorVisibleAlt1047(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[?1047h\x1b[?25h\x1b[?1047l")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after 1047")
	}
}

func TestGhosttyTerminalCursorVisibleAlt1049(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[?1049h\x1b[?25h\x1b[?1049l")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after 1049")
	}
}

func TestGhosttyTerminalCursorVisibleRestoreNoSave(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b8")
	if term.Cursor().Visible {
		t.Fatal("cursor visible")
	}
}

func TestGhosttyTerminalCursorVisibleSoftReset(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[!p")
	if !term.Cursor().Visible {
		t.Fatal("cursor hidden after soft reset")
	}
}

func TestGhosttyTerminalCursorVisibleSoftSaved(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b7\x1b[?25h\x1b[!p\x1b8")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after restore")
	}
}
