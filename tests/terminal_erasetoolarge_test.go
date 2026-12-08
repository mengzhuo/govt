package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalEraseCharsBeyond(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\x1b[1;1H\x1b[100X")
	if got := screenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseCharsBG(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[48:2::1:2:3mABCDE\x1b[1;1H\x1b[2X")
	if got := term.Cell(0, 0).Style.BG; got != RGBColor(1, 2, 3) {
		t.Fatalf("bg = %v", got)
	}
	if got := screenText(term, true); got != "  CDE" {
		t.Fatalf("text = %q", got)
	}
}
