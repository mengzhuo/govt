package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalDECALN(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 2})
	term.WriteString("A\r\nB\x1b#8")
	if c := term.Cursor(); c.X != 0 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := screenText(term, true); got != "EE\nEE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDECALNResetMargins(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 3})
	term.WriteString("\x1b[?6h\x1b[2;3r\x1b#8\x1b[T")
	if got := screenText(term, true); got != "\nEEE\nEEE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDECALNColor(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 3})
	term.WriteString("\x1b[48:2::255:0:0m\x1b[?6h\x1b[2;3r\x1b#8\x1b[T")
	if got := screenText(term, true); got != "\nEEE\nEEE" {
		t.Fatalf("text = %q", got)
	}
	if got := term.Cell(0, 0).Style.BG; got != RGBColor(255, 0, 0) {
		t.Fatalf("bg = %v", got)
	}
}
