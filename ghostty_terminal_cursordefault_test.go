package govt

import "testing"

func TestGhosttyTerminalCursorDefaultUpdate(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.SetDefaultCursor(CursorUnderline, false)
	if c := term.Cursor(); c.Style != CursorUnderline || c.Blink {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyTerminalCursorExplicit(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("\x1b[5 q")
	term.SetDefaultCursor(CursorUnderline, false)
	if c := term.Cursor(); c.Style != CursorBar || !c.Blink {
		t.Fatalf("explicit = %+v", c)
	}
	term.WriteString("\x1b[0 q")
	if c := term.Cursor(); c.Style != CursorUnderline || c.Blink {
		t.Fatalf("default = %+v", c)
	}
}

func TestGhosttyTerminalCursorFullReset(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.SetDefaultCursor(CursorUnderline, false)
	term.WriteString("[5 q")
	term.Reset()
	if c := term.Cursor(); c.Style != CursorUnderline || c.Blink {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyTerminalCursorStyleInvalid(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[5 q\x1b[99 q")
	if c := term.Cursor(); c.Style != CursorBar || !c.Blink {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyTerminalCursorStyleDefault(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SetDefaultCursor(CursorUnderline, false)
	term.WriteString("\x1b[6 q\x1b[ q")
	if c := term.Cursor(); c.Style != CursorUnderline || c.Blink {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyTerminalCursorDefaultAlt(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?1049h")
	term.SetDefaultCursor(CursorUnderline, false)
	term.WriteString("\x1b[?1049l")
	term.Reset()
	if c := term.Cursor(); c.Style != CursorUnderline || c.Blink {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyTerminalCursorDefaultAltActive(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?1049h")
	term.SetDefaultCursor(CursorUnderline, false)
	if c := term.Cursor(); c.Style != CursorUnderline || c.Blink {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyTerminalCursorSoftReset(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[5 q\x1b[!p")
	if c := term.Cursor(); c.Style != CursorBlock || !c.Blink {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyTerminalCursorSoftResetDefault(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.SetDefaultCursor(CursorUnderline, false)
	term.WriteString("\x1b[5 q\x1b[!p")
	if c := term.Cursor(); c.Style != CursorUnderline || c.Blink {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyTerminalCursorSoftResetSaved(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[3;3H\x1b7\x1b[!p\x1b8X")
	if got := ghosttyViewportText(term); got != "\n\n  X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalCursorSoftResetDefaultState(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[5 q\x1b[!p")
	term.SetDefaultCursor(CursorUnderline, false)
	if c := term.Cursor(); c.Style != CursorUnderline || c.Blink {
		t.Fatalf("cursor = %+v", c)
	}
}
