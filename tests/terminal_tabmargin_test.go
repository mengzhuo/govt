package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalTabRightMargin(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[3;6s\x1b[1GX\tA")
	if got := screenText(term, true); got != "X    A" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalTabBackOrigin(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 5})
	term.WriteString("\x1b[?6h\x1b7\x1b[?69h\x1b[5s\x1b8\x1b[ZX")
	if got := screenText(term, true); got != "X" {
		t.Fatalf("text = %q", got)
	}
}
