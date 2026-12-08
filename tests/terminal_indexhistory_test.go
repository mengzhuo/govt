package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalIndexRegionHistory(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1;3r1\r\n2\r\n3")
	term.WriteString("\x1b[4;1HX\x1b[3;1H\x1bDY")
	if got := viewportText(term); got != "2\n3\nY\nX" {
		t.Fatalf("viewport = %q", got)
	}
	if term.ScrollbackLen() < 1 {
		t.Fatalf("scrollback = %d", term.ScrollbackLen())
	}
}

func TestTerminalIndexRegionNoHistory(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5, MaxScrollback: -1})
	term.WriteString("\x1b[1;3r\x1b[4;1HB\x1b[3;1HA\x1bDX")
	if got := screenText(term, true); got != "\nA\n X\nB" {
		t.Fatalf("text = %q", got)
	}
}
