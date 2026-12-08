package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenCloneHyperlink(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("\x1b]8;;https://a\x1b\\A\x1b]8;;\x1b\\")
	id := term.Cell(0, 0).Link
	clone := term.CloneRows(0, 2)
	if got := clone.Cell(0, 0).Link; got != id {
		t.Fatalf("link = %d want %d", got, id)
	}
	if got := clone.HyperlinkURI(id); got != "https://a" {
		t.Fatalf("uri = %q", got)
	}
}

func TestScreenCloneHyperlinkReuse(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3})
	term.WriteString("\x1b]8;;https://a\x1b\\A\x1b]8;;\x1b\\")
	clone := term.CloneRows(0, 2)
	id := clone.Cell(0, 0).Link
	clone.WriteString("\x1b[1;2H\x1b]8;;https://a\x1b\\B\x1b]8;;\x1b\\")
	if got := clone.Cell(1, 0).Link; got != id {
		t.Fatalf("reused = %d want %d", got, id)
	}
}
