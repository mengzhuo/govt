package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalAltScreenStyle(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[38:2::255:0:0m\x1b[?47h")
	if got := term.Screen().Pen().FG; got != RGBColor(255, 0, 0) {
		t.Fatalf("alt pen = %v", got)
	}
	term.WriteString("\x1b[38:2::0:255:0m")
	term.WriteString("\x1b[?47l")
	if got := term.Screen().Pen().FG; got != RGBColor(255, 0, 0) {
		t.Fatalf("primary pen = %v", got)
	}
}

func TestTerminalAltScreen1047Style(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[38:2::255:0:0m\x1b[?1047h")
	if got := term.Screen().Pen().FG; got != RGBColor(255, 0, 0) {
		t.Fatalf("alt pen = %v", got)
	}
	term.WriteString("\x1b[38:2::0:255:0m\x1b[?1047l")
	if got := term.Screen().Pen().FG; got != RGBColor(255, 0, 0) {
		t.Fatalf("primary pen = %v", got)
	}
}

func TestTerminalAltScreen1049Style(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[38:2::255:0:0m\x1b[?1049h")
	if got := term.Screen().Pen().FG; got != RGBColor(255, 0, 0) {
		t.Fatalf("alt pen = %v", got)
	}
	term.WriteString("\x1b[38:2::0:255:0m\x1b[?1049l")
	if got := term.Screen().Pen().FG; got != RGBColor(255, 0, 0) {
		t.Fatalf("primary pen = %v", got)
	}
}
