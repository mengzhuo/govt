package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalPrintSliceLinkWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b]8;;https://a\x1b\\AAAAABBBBB\x1b]8;;\x1b\\")
	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			if term.Cell(x, y).Link == 0 {
				t.Fatalf("cell %d,%d lost link", x, y)
			}
		}
	}
}

func TestTerminalPrintSliceMixedWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[48:2::1:2:3mAA😀BB\x1b[0m")
	if got := viewportText(term); got != "AA😀B\nB" {
		t.Fatalf("text = %q", got)
	}
	if got := term.Cell(0, 0).Style.BG; got != RGBColor(1, 2, 3) {
		t.Fatalf("bg = %v", got)
	}
}
