package govt

import "testing"

func TestGhosttyScreenResizeWideSpacerHead(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 2})
	term.WriteString("  😀")
	if got := ghosttyViewportText(term); got != "  \n😀" {
		t.Fatalf("initial = %q", got)
	}
	if !term.Cell(2, 0).Cont || !term.Cell(0, 1).Wide {
		t.Fatalf("head=%+v wide=%+v", term.Cell(2, 0), term.Cell(0, 1))
	}
	term.Resize(4, 2)
	if got := ghosttyViewportText(term); got != "  😀" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cell(2, 0); c.Rune != '😀' || !c.Wide {
		t.Fatalf("wide = %+v", c)
	}
	if !term.Cell(3, 0).Cont {
		t.Fatalf("tail = %+v", term.Cell(3, 0))
	}
}

func TestGhosttyScreenResizeWideEliminateSpace(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 2})
	term.WriteString("😀")
	term.Resize(1, 2)
	if got := ghosttyViewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenResizeWideSpacerMulti(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 3})
	term.WriteString("xxxyy😀")
	if got := ghosttyViewportText(term); got != "xxx\nyy\n😀" {
		t.Fatalf("initial = %q", got)
	}
	term.Resize(8, 2)
	if got := ghosttyViewportText(term); got != "xxxyy😀" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cell(5, 0); c.Rune != '😀' || !c.Wide || !term.Cell(6, 0).Cont {
		t.Fatalf("cell=%+v tail=%+v", c, term.Cell(6, 0))
	}
}
