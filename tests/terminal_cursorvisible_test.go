package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalCursorVisible(t *testing.T) {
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

func TestTerminalCursorVisibleSave(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b7\x1b[?25h\x1b8")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after restore")
	}
}

func TestTerminalCursorVisibleReset(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l")
	term.Reset()
	if !term.Cursor().Visible {
		t.Fatal("cursor hidden after reset")
	}
}

func TestTerminalCursorVisibleAlt(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[?1049h\x1b[?1049l")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after alt")
	}
}

func TestTerminalCursorVisibleAlt47(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[?47h\x1b[?25h\x1b[?47l")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after 47")
	}
}

func TestTerminalCursorVisibleAlt1047(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[?1047h\x1b[?25h\x1b[?1047l")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after 1047")
	}
}

func TestTerminalCursorVisibleAlt1049(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[?1049h\x1b[?25h\x1b[?1049l")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after 1049")
	}
}

func TestTerminalCursorVisibleRestoreNoSave(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b8")
	if term.Cursor().Visible {
		t.Fatal("cursor visible")
	}
}

func TestTerminalCursorVisibleSoftReset(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b[!p")
	if !term.Cursor().Visible {
		t.Fatal("cursor hidden after soft reset")
	}
}

func TestTerminalCursorVisibleSoftSaved(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?25l\x1b7\x1b[?25h\x1b[!p\x1b8")
	if term.Cursor().Visible {
		t.Fatal("cursor visible after restore")
	}
}
