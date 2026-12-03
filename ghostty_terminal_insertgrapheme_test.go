package govt

import "testing"

func TestGhosttyTerminalInsertBlanksGrapheme(t *testing.T) {
	t.Skip("grapheme insert fixture depends on Ghostty page/row layout")
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027hABC👨‍👩‍👧")
	term.WriteString("\x1b[1;1H\x1b[4@")
	if got := ghosttyScreenText(term, true); got != "    A" {
		t.Fatalf("text = %q cells=%+v %+v %+v %+v %+v", got, term.Cell(0, 0), term.Cell(1, 0), term.Cell(2, 0), term.Cell(3, 0), term.Cell(4, 0))
	}
	for x := 0; x < 5; x++ {
		if len(term.Cell(x, 0).Combining) != 0 {
			t.Fatalf("cell %d retains grapheme %+v", x, term.Cell(x, 0).Combining)
		}
	}
}
