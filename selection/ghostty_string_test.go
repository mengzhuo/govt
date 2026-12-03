package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func selectionAt(term *govt.Terminal, a, b Point) *Selection {
	s := NewAt(term, a)
	s.ExtendAt(term, b)
	return s
}

func TestGhosttySelectionStringBasic(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 3})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	sel := selectionAt(term, Point{Row: 1, Col: 0}, Point{Row: 2, Col: 2})
	if got := sel.TextTrim(term, true); got != "2EFGH\n3IJ" {
		t.Fatalf("basic = %q", got)
	}
}

func TestGhosttySelectionStringOutside(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 10})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	if got := selectionAt(term, Point{Row: 5, Col: 0}, Point{Row: 6, Col: 2}).TextTrim(term, true); got != "" {
		t.Fatalf("outside start = %q", got)
	}
	if got := selectionAt(term, Point{Row: 2, Col: 0}, Point{Row: 6, Col: 2}).TextTrim(term, true); got != "3IJKL" {
		t.Fatalf("outside end = %q", got)
	}
}

func TestGhosttySelectionStringTrim(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 3})
	term.WriteString("1AB  \r\n2EFGH\r\n3IJKL")
	sel := selectionAt(term, Point{Row: 0, Col: 0}, Point{Row: 1, Col: 2})
	if got := sel.TextTrim(term, true); got != "1AB\n2EF" {
		t.Fatalf("trim = %q", got)
	}
	if got := sel.TextTrim(term, false); got != "1AB  \n2EF" {
		t.Fatalf("no trim = %q", got)
	}

	term = govt.New(govt.Options{Cols: 5, Rows: 5})
	term.WriteString("1AB  \r\n\r\n2EFGH\r\n3IJKL")
	sel = selectionAt(term, Point{Row: 0, Col: 0}, Point{Row: 2, Col: 2})
	if got := sel.TextTrim(term, true); got != "1AB\n\n2EF" {
		t.Fatalf("empty line = %q", got)
	}
	if got := sel.TextTrim(term, false); got != "1AB  \n\n2EF" {
		t.Fatalf("empty line no trim = %q", got)
	}
}

func TestGhosttySelectionStringSoftWrap(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 3})
	term.WriteString("1ABCD2EFGH3IJKL")
	sel := selectionAt(term, Point{Row: 1, Col: 0}, Point{Row: 2, Col: 2})
	if got := sel.TextTrim(term, true); got != "2EFGH3IJ" {
		t.Fatalf("soft wrap = %q", got)
	}
}

func TestGhosttySelectionStringWide(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 3})
	term.WriteString("1A⚡")
	for _, tc := range []struct {
		a, b Point
		want string
	}{
		{Point{Row: 0, Col: 0}, Point{Row: 0, Col: 3}, "1A⚡"},
		{Point{Row: 0, Col: 0}, Point{Row: 0, Col: 2}, "1A⚡"},
		{Point{Row: 0, Col: 3}, Point{Row: 0, Col: 3}, "⚡"},
	} {
		if got := selectionAt(term, tc.a, tc.b).TextTrim(term, true); got != tc.want {
			t.Fatalf("wide %+v = %q", tc, got)
		}
	}
}

func TestGhosttySelectionStringWideHeader(t *testing.T) {
	t.Skip("govt wraps a wide char that does not fit at the final column")
	term := govt.New(govt.Options{Cols: 5, Rows: 3})
	term.WriteString("1ABC⚡")
	sel := selectionAt(term, Point{Row: 0, Col: 0}, Point{Row: 0, Col: 4})
	if got := sel.TextTrim(term, true); got != "1ABC⚡" {
		t.Fatalf("header = %q", got)
	}
}

func TestGhosttySelectionStringEmptySoftWrap(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 2})
	term.WriteString("👨")
	term.WriteString("      ")
	sel := selectionAt(term, Point{Row: 0, Col: 1}, Point{Row: 0, Col: 2})
	if got := sel.TextTrim(term, true); got != "👨" {
		t.Fatalf("empty wrap = %q", got)
	}
}

func TestGhosttySelectionStringZWJ(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 1})
	term.WriteString("👨‍")
	sel := selectionAt(term, Point{Row: 0, Col: 0}, Point{Row: 0, Col: 1})
	if got := sel.TextTrim(term, true); got != "👨‍" {
		t.Fatalf("zwj = %q", got)
	}
}
