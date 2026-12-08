package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalPrintRepeat(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\x1b[b")
	if got := screenText(term, true); got != "AA" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalPrintRepeatWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("    A\x1b[b")
	if got := screenText(term, true); got != "    A\nA" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalPrintRepeatEmpty(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[b")
	if got := screenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}
