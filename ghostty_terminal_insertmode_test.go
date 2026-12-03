package govt

import "testing"

func TestGhosttyTerminalInsertMode(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2})
	term.WriteString("hello\x1b[1;2H\x1b[4hX")
	if got := ghosttyScreenText(term, true); got != "hXello" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertModeNoWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("hello\x1b[1;2H\x1b[4hX")
	if got := ghosttyScreenText(term, true); got != "hXell" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertModeEnd(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("hello\x1b[4hX")
	if got := ghosttyScreenText(term, true); got != "hello\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertModeWide(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("hello\x1b[1;2H\x1b[4h😀")
	if got := ghosttyScreenText(term, true); got != "h😀el" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertModeWideEnd(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("well\x1b[4h😀")
	if got := ghosttyScreenText(term, true); got != "well\n😀" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertModePushWide(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("123😀\x1b[1;1H\x1b[4hX")
	if got := ghosttyScreenText(term, true); got != "X123" {
		t.Fatalf("text = %q", got)
	}
}
