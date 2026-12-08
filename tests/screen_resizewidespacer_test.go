package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenResizeWideSpacerHead(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 2})
	term.WriteString("  😀")
	if got := viewportText(term); got != "  \n😀" {
		t.Fatalf("initial = %q", got)
	}
	if !term.Cell(2, 0).Cont || !term.Cell(0, 1).Wide {
		t.Fatalf("head=%+v wide=%+v", term.Cell(2, 0), term.Cell(0, 1))
	}
	term.Resize(4, 2)
	if got := viewportText(term); got != "  😀" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cell(2, 0); c.Rune != '😀' || !c.Wide {
		t.Fatalf("wide = %+v", c)
	}
	if !term.Cell(3, 0).Cont {
		t.Fatalf("tail = %+v", term.Cell(3, 0))
	}
}

func TestScreenResizeWideEliminateSpace(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 2})
	term.WriteString("😀")
	term.Resize(1, 2)
	if got := viewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenResizeWideSpacerMulti(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 3})
	term.WriteString("xxxyy😀")
	if got := viewportText(term); got != "xxx\nyy\n😀" {
		t.Fatalf("initial = %q", got)
	}
	term.Resize(8, 2)
	if got := viewportText(term); got != "xxxyy😀" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cell(5, 0); c.Rune != '😀' || !c.Wide || !term.Cell(6, 0).Cont {
		t.Fatalf("cell=%+v tail=%+v", c, term.Cell(6, 0))
	}
}
