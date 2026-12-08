package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalIndex(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("\x1bDA")
	if got := screenText(term, true); got != "\nA" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalIndexBottom(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("\x1b[5;1HA\x1b[D\x1bDB")
	if got := screenText(term, true); got != "\n\n\nA\nB" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalIndexHyperlink(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("\x1b[5;1H\x1b]8;;http://example.com\x1b\\A\x1b]8;;\x1b\\\x1b[D\x1bDB")
	if got := screenText(term, true); got != "\n\n\nA\nB" {
		t.Fatalf("text = %q", got)
	}
	if term.Cell(0, 3).Link == 0 {
		t.Fatal("link lost")
	}
}
