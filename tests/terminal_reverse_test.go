package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalReverseIndex(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("A\r\nB\r\nC\x1bMD")
	if got := screenText(term, true); got != "A\nBD\nC" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalReverseIndexTop(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\x1b[2;1HB\x1b[3;1HC\x1b[1;1H\x1bMX")
	if got := screenText(term, true); got != "X\nA\nB\nC" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalReverseIndexNotTop(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\x1b[2;1HB\x1b[3;1HC\x1b[2;1H\x1bMX")
	if got := screenText(term, true); got != "X\nB\nC" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalReverseIndexOutside(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\x1b[2;1HB\x1b[3;1HC")
	term.WriteString("\x1b[2;3r\x1b[1;1H\x1bM")
	if got := screenText(term, true); got != "A\nB\nC" {
		t.Fatalf("text = %q", got)
	}
}
