package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalCursorUp(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[3;1HA\x1b[10AX")
	if got := screenText(term, true); got != " X\n\nA" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorUpMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[2;4r\x1b[3;1HA\x1b[5AX")
	if got := screenText(term, true); got != "\n X\nA" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorUpAboveMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[3;5r\x1b[3;1HA\x1b[2;1H\x1b[10AX")
	if got := screenText(term, true); got != "X\n\nA" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorUpWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[AX")
	if got := screenText(term, true); got != "ABCDX" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorLeft(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("A\r\nB\x1b[100D")
	if got := screenText(term, true); got != "A\nB" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorLeftMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[3s\x1b[1;4H\x1b[100DX")
	if got := screenText(term, true); got != "  X" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalBackspaceMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[3s\x1b[1;3H\bX")
	if got := screenText(term, true); got != "  X" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorLeftPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[DX")
	if got := screenText(term, true); got != "ABCXE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorLeftPendingLong(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[3DX")
	if got := screenText(term, true); got != "AXCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorLeftBeforeMargin(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[3;5s\x1b[1;1H\x1b[10D")
	if c := term.Cursor(); c.X != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestTerminalCursorLeftStopsMargin(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[3;5s\x1b[1;6H\x1b[10D")
	if c := term.Cursor(); c.X != 2 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestTerminalCursorLeftNoWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1;1H\x1b[10D")
	if c := term.Cursor(); c.X != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestTerminalCursorLeftPendingLonger(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[4DX")
	if got := screenText(term, true); got != "XBCDE" {
		t.Fatalf("text = %q", got)
	}
}
