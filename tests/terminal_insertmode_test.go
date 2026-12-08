package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInsertMode(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2})
	term.WriteString("hello\x1b[1;2H\x1b[4hX")
	if got := screenText(term, true); got != "hXello" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertModeNoWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("hello\x1b[1;2H\x1b[4hX")
	if got := screenText(term, true); got != "hXell" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertModeEnd(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("hello\x1b[4hX")
	if got := screenText(term, true); got != "hello\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertModeWide(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("hello\x1b[1;2H\x1b[4h😀")
	if got := screenText(term, true); got != "h😀el" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertModeWideEnd(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("well\x1b[4h😀")
	if got := screenText(term, true); got != "well\n😀" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertModePushWide(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("123😀\x1b[1;1H\x1b[4hX")
	if got := screenText(term, true); got != "X123" {
		t.Fatalf("text = %q", got)
	}
}
