package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalReverseIndexMargins(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\x1b[2;1HB\x1b[3;1HC")
	term.WriteString("\x1b[2;3r\x1b[2;1H\x1bM")
	if got := screenText(term, true); got != "A\n\nB" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalReverseIndexOutsideMargins(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A\x1b[2;1HB\x1b[3;1HC")
	term.WriteString("\x1b[2;3r\x1b[1;1H\x1bM")
	if got := screenText(term, true); got != "A\nB\nC" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalReverseIndexColumns(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\x1b[2;1HDEF\x1b[3;1HGHI")
	term.WriteString("\x1b[?69h\x1b[2;3s\x1b[1;2H\x1bM")
	if got := screenText(term, true); got != "A\nDBC\nGEF\n HI" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalReverseIndexOutsideColumns(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\x1b[2;1HDEF\x1b[3;1HGHI")
	term.WriteString("\x1b[?69h\x1b[2;3s\x1b[1;1H\x1bM")
	if got := screenText(term, true); got != "ABC\nDEF\nGHI" {
		t.Fatalf("text = %q", got)
	}
}
