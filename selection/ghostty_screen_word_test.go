package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func wordPoints(s *Selection, term *govt.Terminal) (Point, Point) {
	r, _ := s.Resolve(term)
	return r.Start, r.End
}

func TestGhosttyScreenSelectWord(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 10})
	term.WriteString("ABC  DEF\r\n 123\r\n456")
	cases := []struct {
		p          Point
		start, end Point
	}{
		{Point{Row: 0, Col: 0}, Point{Row: 0, Col: 0}, Point{Row: 0, Col: 2}},
		{Point{Row: 0, Col: 2}, Point{Row: 0, Col: 0}, Point{Row: 0, Col: 2}},
		{Point{Row: 0, Col: 1}, Point{Row: 0, Col: 0}, Point{Row: 0, Col: 2}},
		{Point{Row: 0, Col: 3}, Point{Row: 0, Col: 3}, Point{Row: 0, Col: 4}},
		{Point{Row: 1, Col: 0}, Point{Row: 1, Col: 0}, Point{Row: 1, Col: 0}},
		{Point{Row: 2, Col: 1}, Point{Row: 2, Col: 0}, Point{Row: 2, Col: 2}},
	}
	for _, tc := range cases {
		sel := SelectWord(term, tc.p)
		start, end := wordPoints(sel, term)
		if start != tc.start || end != tc.end {
			t.Fatalf("%+v = %+v %+v", tc.p, start, end)
		}
	}
}

func TestGhosttyScreenSelectWordHardBreak(t *testing.T) {
	cases := []struct {
		cols int
		text string
	}{
		{5, "abcde\r\nfghij"},
		{5, "     \r\n     "},
		{1, "a\r\nb"},
		{1, " \r\n "},
	}
	for _, tc := range cases {
		term := govt.New(govt.Options{Cols: tc.cols, Rows: 2})
		term.WriteString(tc.text)
		for y := 0; y < 2; y++ {
			for x := 0; x < tc.cols; x++ {
				sel := SelectWordWithBoundary(term, Point{Row: y, Col: x}, []rune{0, ' '})
				start, end := wordPoints(sel, term)
				if start != (Point{Row: y, Col: 0}) || end != (Point{Row: y, Col: tc.cols - 1}) {
					t.Fatalf("%dx%d at %d,%d = %+v %+v", tc.cols, 2, x, y, start, end)
				}
			}
		}
	}
}

func TestGhosttyScreenSelectWordSoftWrap(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 10})
	term.WriteString(" 1234012\r\n 123")
	for _, tc := range []struct {
		p          Point
		start, end Point
	}{
		{Point{Row: 0, Col: 1}, Point{Row: 0, Col: 1}, Point{Row: 1, Col: 2}},
		{Point{Row: 1, Col: 1}, Point{Row: 0, Col: 1}, Point{Row: 1, Col: 2}},
		{Point{Row: 0, Col: 3}, Point{Row: 0, Col: 1}, Point{Row: 1, Col: 2}},
	} {
		sel := SelectWord(term, tc.p)
		start, end := wordPoints(sel, term)
		if start != tc.start || end != tc.end {
			t.Fatalf("%+v = %+v %+v", tc.p, start, end)
		}
	}
}

func TestGhosttyScreenSelectWordWhitespace(t *testing.T) {
	term := govt.New(govt.Options{Cols: 5, Rows: 10})
	term.WriteString("1       1\r\n 123")
	for _, tc := range []struct {
		p          Point
		start, end Point
	}{
		{Point{Row: 0, Col: 1}, Point{Row: 0, Col: 1}, Point{Row: 1, Col: 2}},
		{Point{Row: 1, Col: 1}, Point{Row: 0, Col: 1}, Point{Row: 1, Col: 2}},
		{Point{Row: 0, Col: 3}, Point{Row: 0, Col: 1}, Point{Row: 1, Col: 2}},
	} {
		sel := SelectWord(term, tc.p)
		start, end := wordPoints(sel, term)
		if start != tc.start || end != tc.end {
			t.Fatalf("%+v = %+v %+v", tc.p, start, end)
		}
	}
}

func TestGhosttyScreenSelectWordWide(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 4})
	term.WriteString("日本語")
	for x := 0; x <= 5; x++ {
		sel := SelectWord(term, Point{Row: 0, Col: x})
		start, end := wordPoints(sel, term)
		if start != (Point{Row: 0, Col: 0}) || end != (Point{Row: 0, Col: 5}) {
			t.Fatalf("wide at %d = %+v %+v", x, start, end)
		}
		if got := sel.Text(term); got != "日本語" {
			t.Fatalf("text = %q", got)
		}
	}

	custom := []rune{0, '語'}
	term2 := govt.New(govt.Options{Cols: 5, Rows: 4})
	term2.WriteString("a語b")
	for _, tc := range []struct {
		col  int
		want string
	}{
		{0, "a"}, {1, "語"}, {2, "語"}, {3, "b"},
	} {
		sel := SelectWordWithBoundary(term2, Point{Row: 0, Col: tc.col}, custom)
		start, end := wordPoints(sel, term2)
		if start.Col != tc.col && !(tc.col == 2 && start.Col == 1) {
			t.Fatalf("start %d = %+v", tc.col, start)
		}
		if end.Col < start.Col {
			t.Fatalf("end %d = %+v", tc.col, end)
		}
		if got := sel.Text(term2); got != tc.want {
			t.Fatalf("custom %d = %q, want %q", tc.col, got, tc.want)
		}
	}
}
