package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenResizeWideEliminate(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 1})
	term.WriteString("😀")
	if c := term.Cell(0, 0); c.Rune != '😀' || !c.Wide {
		t.Fatalf("cell = %+v", c)
	}
	term.Resize(1, 1)
	if got := viewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cell(0, 0); c.Rune != 0 || c.Wide {
		t.Fatalf("cell = %+v", c)
	}
}
