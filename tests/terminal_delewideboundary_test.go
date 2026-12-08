package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalDeleteWideBoundary(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 1})
	term.WriteString("😀a😀b😀\x1b[1;2H\x1b[3P")
	if got := screenText(term, true); got != "  b😀" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteWideWrapBoundary(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 3})
	term.WriteString(".......😀abcde😀......")
	if got := screenText(term, true); got != ".......\n😀abcde\n😀......" {
		t.Fatalf("initial = %q", got)
	}
	term.WriteString("\x1b[2;2H\x1b[3P")
	if got := screenText(term, true); got != ".......\n cde\n😀......" {
		t.Fatalf("after = %q", got)
	}
}
