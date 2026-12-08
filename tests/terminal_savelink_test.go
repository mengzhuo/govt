package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalSaveHyperlink(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 3})
	term.WriteString("\x1b]8;;http://example.com\x1b\\A")
	before := term.Cell(0, 0).Link
	if before == 0 {
		t.Fatal("link missing")
	}
	term.WriteString("\x1b[s\x1b[uB")
	if a, b := term.Cell(0, 0).Link, term.Cell(1, 0).Link; a != before || b != before {
		t.Fatalf("links = %d %d want %d", a, b, before)
	}
}
