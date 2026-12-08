package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalEraseDisplayBelow(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI\x1b[2;2H\x1b[J")
	if got := screenText(term, true); got != "ABC\nD" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseDisplayBelowBackground(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI\x1b[2;2H\x1b[48:2::255:0:0m\x1b[J")
	if got := screenText(term, true); got != "ABC\nD" {
		t.Fatalf("text = %q", got)
	}
	for x := 1; x < 5; x++ {
		if got := term.Cell(x, 1).Style.BG; got != RGBColor(255, 0, 0) {
			t.Fatalf("cell %d bg = %v", x, got)
		}
	}
}

func TestTerminalEraseDisplayBelowWide(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("AB橋C\r\nDE橋F\r\nGH橋I\x1b[2;4H\x1b[J")
	if got := screenText(term, true); got != "AB橋C\nDE" {
		t.Fatalf("text = %q", got)
	}
}
