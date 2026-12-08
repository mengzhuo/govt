package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalAltIndexFull(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[?1049hA\r\nB\r\nC\x1bD\rD")
	if got := screenText(term, true); got != "B\nC\nD" {
		t.Fatalf("alt = %q", got)
	}
	term.WriteString("\x1b[?1049l")
	if got := screenText(term, true); got != "" {
		t.Fatalf("primary = %q", got)
	}
}

func TestTerminalAltIndexRegion(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?1049h1\r\n2\r\n3\r\n4\r\n5")
	term.WriteString("\x1b[1;4r\x1b[4;1H\x1bDX")
	if got := screenText(term, true); got != "2\n3\n4\nX\n5" {
		t.Fatalf("alt = %q", got)
	}
}
