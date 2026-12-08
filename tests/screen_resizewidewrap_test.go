package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenResizeWideWrap(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 3})
	term.WriteString("x😀")
	if c := term.Cell(1, 0); c.Rune != '😀' || !c.Wide || !term.Cell(2, 0).Cont {
		t.Fatalf("initial = %+v tail=%+v", c, term.Cell(2, 0))
	}
	term.Resize(2, 3)
	if got := viewportText(term); got != "x\n😀" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cell(1, 0); !c.Cont {
		t.Fatalf("spacer head = %+v", c)
	}
	if !term.Screen().Row(0).Wrapped {
		t.Fatal("row not wrapped")
	}
}
