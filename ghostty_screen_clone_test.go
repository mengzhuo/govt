package govt

import "testing"

func TestGhosttyScreenCloneBasic(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	c := term.CloneRows(1, 1)
	if got := ghosttyViewportText(c); got != "2EFGH" {
		t.Fatalf("one = %q", got)
	}
	c = term.CloneRows(1, 2)
	if got := ghosttyViewportText(c); got != "2EFGH\n3IJKL" {
		t.Fatalf("two = %q", got)
	}
}

func TestGhosttyScreenCloneEmpty(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	c := term.CloneRows(0, -1)
	if got := ghosttyViewportText(c); got != "" {
		t.Fatalf("empty = %q", got)
	}
}

func TestGhosttyScreenCloneOneLine(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	if got := ghosttyViewportText(term.CloneRows(0, 0)); got != "1ABCD" {
		t.Fatalf("line = %q", got)
	}
}

func TestGhosttyScreenCloneEmptyActive(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	if got := ghosttyViewportText(term.CloneRows(0, 0)); got != "" {
		t.Fatalf("empty = %q", got)
	}
}

func TestGhosttyScreenCloneOneLineSpace(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("1ABC")
	if got := ghosttyViewportText(term.CloneRows(0, 0)); got != "1ABC" {
		t.Fatalf("line = %q", got)
	}
}
