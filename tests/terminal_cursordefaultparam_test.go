package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalCursorRightDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[1;1H\x1b[CX")
	if got := screenText(term, true); got != " X" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorLeftDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[1;3H\x1b[DX")
	if got := screenText(term, true); got != " X" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorDownDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[1;1H\x1b[BX")
	if got := screenText(term, true); got != "\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorUpDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[3;1H\x1b[AX")
	if got := screenText(term, true); got != "\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorPosDefaultEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[3;3H\x1b[HX")
	if got := screenText(term, true); got != "X" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorPosZeroEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[3;3H\x1b[0;0HX")
	if got := screenText(term, true); got != "X" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorHVPZeroEscape(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[3;3H\x1b[0;0fX")
	if got := screenText(term, true); got != "X" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorPosRowOnly(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[2HX")
	if got := screenText(term, true); got != "\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalCursorPosColOnly(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[;3HX")
	if got := screenText(term, true); got != "  X" {
		t.Fatalf("text = %q", got)
	}
}
