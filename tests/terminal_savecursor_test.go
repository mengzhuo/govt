package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalSaveCursorPosition(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[1;5HA\x1b7\x1b[1;1HB\x1b8X")
	if got := screenText(term, true); got != "B   AX" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalSaveCursorPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1;5HA\x1b7\x1b[1;1HB\x1b8X")
	if got := screenText(term, true); got != "B   A\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalSaveCursorOrigin(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[?6h\x1b7\x1b[?69h\x1b[3;5s\x1b[2;4r\x1b8X")
	if got := screenText(term, true); got != "X" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalSaveCursorResize(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b[1;10H\x1b7")
	term.Resize(5, 5)
	term.WriteString("\x1b8X")
	if got := screenText(term, true); got != "    X" {
		t.Fatalf("text = %q", got)
	}
}
