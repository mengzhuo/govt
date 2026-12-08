package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInsertBlanksGrapheme(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027hABC👨‍👩‍👧")
	term.WriteString("\x1b[1;1H\x1b[4@")
	if got := screenText(term, true); got != "    A" {
		t.Fatalf("text = %q cells=%+v %+v %+v %+v %+v", got, term.Cell(0, 0), term.Cell(1, 0), term.Cell(2, 0), term.Cell(3, 0), term.Cell(4, 0))
	}
	for x := 0; x < 5; x++ {
		if term.Cell(x, 0).CombiningLen() != 0 {
			t.Fatalf("cell %d retains grapheme %+v", x, term.Cell(x, 0).CombiningRunes())
		}
	}
}
