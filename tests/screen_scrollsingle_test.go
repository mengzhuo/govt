package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenScrollSingleNoHistory(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 1, MaxScrollback: -1})
	term.WriteString("1ABCD\x1b[S")
	if got := viewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
	if !term.IsDirty(0) {
		t.Fatal("row not dirty")
	}
}

func TestScreenScrollSingleHistory(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 1, MaxScrollback: 1})
	term.WriteString("1ABCD\x1b[S")
	if got := viewportText(term); got != "" {
		t.Fatalf("active = %q", got)
	}
	term.ScrollToRow(0)
	if got := viewportText(term); got != "1ABCD" {
		t.Fatalf("history = %q", got)
	}
}

func TestScreenScrollingBG(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1})
	term.WriteString("\x1b[48:2::155:0:0m1ABCD\r\n2EFGH\r\n3IJKL\x1b[S")
	if got := viewportText(term); got != "2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
	if got := term.Cell(0, 2).Style.BG; got != RGBColor(155, 0, 0) {
		t.Fatalf("bg = %v", got)
	}
	for y := 0; y < 3; y++ {
		if !term.IsDirty(y) {
			t.Fatalf("row %d clean", y)
		}
	}
}
