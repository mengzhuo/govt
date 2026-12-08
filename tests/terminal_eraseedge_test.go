package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalEraseCompleteWideEdge(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[2J\x1b[1;5H漢")
	term.WriteString("\x1b[2J")
	if c := term.Cell(4, 0); c.Wide || c.Cont || c.Rune != 0 {
		t.Fatalf("cell after erase = %+v", c)
	}
	term.WriteString("\x1b[1;5H☺\uFE0F\x1b[2J")
	if c := term.Cell(4, 0); c.Wide || c.Cont || c.Rune != 0 {
		t.Fatalf("VS16 cell after erase = %+v", c)
	}
}
