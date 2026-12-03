package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func linePoints(s *Selection, term *govt.Terminal) (Point, Point) {
	r, _ := s.Resolve(term)
	return r.Start, r.End
}

func TestGhosttyScreenSelectLine(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 10})
	term.WriteString("ABC  DEF\r\n 123\r\n456")
	for _, col := range []int{0, 7, 3, 9} {
		sel := SelectLine(term, Point{Row: 0, Col: col})
		start, end := linePoints(sel, term)
		if start != (Point{Row: 0, Col: 0}) || end != (Point{Row: 0, Col: 7}) {
			t.Fatalf("col %d = %+v %+v", col, start, end)
		}
	}
}

func TestGhosttyScreenSelectLineSoftWrap(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 10})
	term.WriteString(" 12 34012   \r\n 123")
	sel := SelectLine(term, Point{Row: 0, Col: 1})
	start, end := linePoints(sel, term)
	if start != (Point{Row: 0, Col: 1}) || end != (Point{Row: 1, Col: 3}) {
		t.Fatalf("soft wrap = %+v %+v", start, end)
	}
}

func TestGhosttyScreenSelectLineFullSoftWrap(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 5})
	term.WriteString("1ABCD2EFGH\r\n3IJKL")
	sel := SelectLine(term, Point{Row: 1, Col: 2})
	start, end := linePoints(sel, term)
	if start != (Point{Row: 0, Col: 0}) || end != (Point{Row: 1, Col: 4}) {
		t.Fatalf("full wrap = %+v %+v", start, end)
	}
}

func TestGhosttyScreenSelectLineBlank(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 10})
	term.WriteString(" 12 34012             \r\n 123")
	for _, tc := range []struct {
		p          Point
		start, end Point
	}{
		{Point{Row: 0, Col: 1}, Point{Row: 0, Col: 1}, Point{Row: 1, Col: 3}},
		{Point{Row: 1, Col: 1}, Point{Row: 0, Col: 1}, Point{Row: 1, Col: 3}},
		{Point{Row: 0, Col: 3}, Point{Row: 0, Col: 1}, Point{Row: 1, Col: 3}},
	} {
		sel := SelectLine(term, tc.p)
		start, end := linePoints(sel, term)
		if start != tc.start || end != tc.end {
			t.Fatalf("%+v = %+v %+v", tc.p, start, end)
		}
	}
}

func TestGhosttyScreenSelectLineNoTrim(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 10})
	term.WriteString(" 12 34012   \r\n 123")
	sel := SelectLineWithWhitespace(term, Point{Row: 0, Col: 1}, false)
	start, end := linePoints(sel, term)
	if start != (Point{Row: 0, Col: 0}) || end != (Point{Row: 2, Col: 4}) {
		t.Fatalf("no trim = %+v %+v", start, end)
	}
	term.WriteString("\r\n\r\nXYZ")
	sel = SelectLineWithWhitespace(term, Point{Row: 3, Col: 1}, false)
	start, end = linePoints(sel, term)
	if start != (Point{Row: 3, Col: 0}) || end != (Point{Row: 3, Col: 4}) {
		t.Fatalf("plain no trim = %+v %+v", start, end)
	}
}
