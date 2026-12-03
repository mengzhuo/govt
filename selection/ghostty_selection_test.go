package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func ghosttySel(term *govt.Terminal, a, b Point, rect bool) *Selection {
	var s *Selection
	if rect {
		s = NewRect(term, a)
	} else {
		s = NewAt(term, a)
	}
	s.ExtendAt(term, b)
	return s
}

func selectionPoints(s *Selection, term *govt.Terminal) (Point, Point, bool) {
	r, ok := s.Resolve(term)
	return r.Start, r.End, ok
}

func TestGhosttySelectionAdjustRight(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 10})
	term.WriteString("A1234\r\nB5678\r\nC1234\r\nD5678")
	cases := []struct{ a, b, want Point }{
		{Point{1, 5}, Point{3, 3}, Point{3, 4}},
		{Point{1, 4}, Point{2, 4}, Point{3, 0}},
		{Point{1, 5}, Point{3, 4}, Point{3, 4}},
	}
	for _, tc := range cases {
		s := ghosttySel(term, tc.a, tc.b, false)
		s.Adjust(term, DirectionRight)
		end := s.cursor
		if end != tc.want {
			t.Fatalf("right %+v = %+v", tc, end)
		}
	}
}

func TestGhosttySelectionAdjustLeft(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 10})
	term.WriteString("A1234\r\nB5678\r\nC1234\r\nD5678")
	cases := []struct{ a, b, want Point }{
		{Point{1, 5}, Point{3, 3}, Point{3, 2}},
		{Point{1, 5}, Point{3, 0}, Point{2, 4}},
	}
	for _, tc := range cases {
		s := ghosttySel(term, tc.a, tc.b, false)
		s.Adjust(term, DirectionLeft)
		end := s.cursor
		if end != tc.want {
			t.Fatalf("left %+v = %+v", tc, end)
		}
	}
}

func TestGhosttySelectionAdjustLeftSkipsBlanks(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 10})
	term.WriteString("A1234\r\nB5678\r\nC12\r\nD56")
	cases := []struct{ a, b, want Point }{
		{Point{1, 5}, Point{3, 4}, Point{3, 2}},
		{Point{1, 5}, Point{3, 0}, Point{2, 2}},
	}
	for _, tc := range cases {
		s := ghosttySel(term, tc.a, tc.b, false)
		s.Adjust(term, DirectionLeft)
		end := s.cursor
		if end != tc.want {
			t.Fatalf("left blanks %+v = %+v", tc, end)
		}
	}
}

func TestGhosttySelectionAdjustUpDown(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 10})
	term.WriteString("A\r\nB\r\nC\r\nD\r\nE")
	s := ghosttySel(term, Point{1, 5}, Point{3, 3}, false)
	s.Adjust(term, DirectionUp)
	end := s.cursor
	if end != (Point{2, 3}) {
		t.Fatalf("up = %+v", end)
	}
	s = ghosttySel(term, Point{1, 5}, Point{3, 3}, false)
	s.Adjust(term, DirectionDown)
	end = s.cursor
	if end != (Point{4, 3}) {
		t.Fatalf("down = %+v", end)
	}
	s = ghosttySel(term, Point{1, 5}, Point{4, 3}, false)
	s.Adjust(term, DirectionDown)
	end = s.cursor
	if end != (Point{4, 9}) {
		t.Fatalf("down bottom = %+v", end)
	}
	s = ghosttySel(term, Point{1, 5}, Point{0, 3}, false)
	s.Adjust(term, DirectionUp)
	end = s.cursor
	if end != (Point{0, 0}) {
		t.Fatalf("up top = %+v", end)
	}
}

func TestGhosttySelectionAdjustDownPartial(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 10})
	term.WriteString("A\r\nB\r\nC")
	s := ghosttySel(term, Point{1, 4}, Point{2, 3}, false)
	s.Adjust(term, DirectionDown)
	end := s.cursor
	if end != (Point{2, 9}) {
		t.Fatalf("down partial = %+v", end)
	}
}

func TestGhosttySelectionAdjustHomeEnd(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 10})
	term.WriteString("A\r\nB\r\nC")
	s := ghosttySel(term, Point{1, 4}, Point{2, 1}, false)
	s.Adjust(term, DirectionHome)
	end := s.cursor
	if end != (Point{0, 0}) {
		t.Fatalf("home = %+v", end)
	}
	s = ghosttySel(term, Point{0, 4}, Point{1, 1}, false)
	s.Adjust(term, DirectionEnd)
	end = s.cursor
	if end != (Point{2, 9}) {
		t.Fatalf("end = %+v", end)
	}
}

func TestGhosttySelectionAdjustLineEdges(t *testing.T) {
	term := govt.New(govt.Options{Cols: 8, Rows: 10})
	term.WriteString("A12 B34\r\nC12 D34")
	s := ghosttySel(term, Point{1, 5}, Point{1, 5}, false)
	s.Adjust(term, DirectionBeginningOfLine)
	end := s.cursor
	if end != (Point{1, 0}) {
		t.Fatalf("beginning = %+v", end)
	}
	s = ghosttySel(term, Point{0, 1}, Point{0, 1}, false)
	s.Adjust(term, DirectionEndOfLine)
	end = s.cursor
	if end != (Point{0, 7}) {
		t.Fatalf("end line = %+v", end)
	}
}

func TestGhosttySelectionOrderStandard(t *testing.T) {
	term := govt.New(govt.Options{Cols: 100, Rows: 100})
	cases := []struct {
		a, b Point
		want Order
	}{
		{Point{1, 2}, Point{2, 2}, OrderForward},
		{Point{2, 2}, Point{1, 2}, OrderReverse},
		{Point{1, 2}, Point{1, 3}, OrderForward},
		{Point{1, 2}, Point{1, 2}, OrderForward},
		{Point{1, 2}, Point{1, 1}, OrderReverse},
	}
	for _, tc := range cases {
		if got := ghosttySel(term, tc.a, tc.b, false).Order(term); got != tc.want {
			t.Fatalf("order %+v = %v", tc, got)
		}
	}
}

func TestGhosttySelectionOrderRectangle(t *testing.T) {
	term := govt.New(govt.Options{Cols: 100, Rows: 100})
	cases := []struct {
		a, b Point
		want Order
	}{
		{Point{1, 1}, Point{2, 2}, OrderForward},
		{Point{2, 2}, Point{1, 1}, OrderReverse},
		{Point{1, 3}, Point{3, 1}, OrderMirroredForward},
		{Point{3, 1}, Point{1, 3}, OrderMirroredReverse},
		{Point{1, 1}, Point{1, 3}, OrderForward},
		{Point{1, 3}, Point{1, 1}, OrderReverse},
		{Point{1, 2}, Point{3, 2}, OrderForward},
		{Point{3, 2}, Point{1, 2}, OrderReverse},
	}
	for _, tc := range cases {
		if got := ghosttySel(term, tc.a, tc.b, true).Order(term); got != tc.want {
			t.Fatalf("rect order %+v = %v", tc, got)
		}
	}
}

func TestGhosttySelectionCorners(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 10})
	s := ghosttySel(term, Point{1, 1}, Point{1, 3}, true)
	if got := s.TopLeft(term); got != (Point{1, 1}) {
		t.Fatalf("topLeft forward = %+v", got)
	}
	if got := s.BottomRight(term); got != (Point{1, 3}) {
		t.Fatalf("bottomRight forward = %+v", got)
	}
	s = ghosttySel(term, Point{1, 3}, Point{3, 1}, true)
	if got := s.TopLeft(term); got != (Point{1, 1}) {
		t.Fatalf("topLeft mirrored = %+v", got)
	}
	if got := s.BottomRight(term); got != (Point{3, 3}) {
		t.Fatalf("bottomRight mirrored = %+v", got)
	}
}

func TestGhosttySelectionContains(t *testing.T) {
	term := govt.New(govt.Options{Cols: 15, Rows: 15})
	cases := []struct {
		a, b Point
		rect bool
		p    Point
		want bool
	}{
		{Point{1, 5}, Point{2, 3}, false, Point{1, 6}, true},
		{Point{1, 5}, Point{2, 3}, false, Point{2, 1}, true},
		{Point{1, 5}, Point{2, 3}, false, Point{1, 1}, false},
		{Point{1, 5}, Point{2, 3}, false, Point{2, 5}, false},
		{Point{2, 3}, Point{1, 5}, false, Point{1, 6}, true},
		{Point{1, 5}, Point{1, 8}, false, Point{1, 6}, true},
		{Point{1, 5}, Point{1, 8}, false, Point{1, 9}, false},
		{Point{3, 3}, Point{9, 7}, true, Point{6, 5}, true},
		{Point{3, 3}, Point{9, 7}, true, Point{6, 2}, false},
		{Point{3, 3}, Point{9, 7}, true, Point{6, 8}, false},
		{Point{9, 7}, Point{3, 3}, true, Point{6, 5}, true},
	}
	for _, tc := range cases {
		s := ghosttySel(term, tc.a, tc.b, tc.rect)
		if got := s.Contains(term, tc.p); got != tc.want {
			t.Fatalf("contains %+v = %v", tc, got)
		}
	}
}

func TestGhosttySelectionContainedRow(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 5})
	s := ghosttySel(term, Point{1, 5}, Point{3, 3}, false)
	for _, tc := range []struct {
		row  int
		want *Selection
	}{
		{1, &Selection{anchor: Point{1, 5}, cursor: Point{1, 9}, kind: Cell}},
		{2, &Selection{anchor: Point{2, 0}, cursor: Point{2, 9}, kind: Cell}},
		{3, &Selection{anchor: Point{3, 0}, cursor: Point{3, 3}, kind: Cell}},
	} {
		got := s.ContainedRow(term, Point{Row: tc.row, Col: 1})
		if got == nil || got.anchor != tc.want.anchor || got.cursor != tc.want.cursor {
			t.Fatalf("contained row %d = %+v", tc.row, got)
		}
	}
	if s.ContainedRow(term, Point{Row: 4, Col: 1}) != nil {
		t.Fatal("row outside selection")
	}
}

func TestGhosttySelectionRectContainedRow(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 5})
	s := ghosttySel(term, Point{1, 3}, Point{3, 6}, true)
	for _, tc := range []struct {
		row  int
		want *Selection
	}{
		{1, &Selection{anchor: Point{1, 3}, cursor: Point{1, 6}, kind: Cell, rectangle: true}},
		{2, &Selection{anchor: Point{2, 3}, cursor: Point{2, 6}, kind: Cell, rectangle: true}},
		{3, &Selection{anchor: Point{3, 3}, cursor: Point{3, 6}, kind: Cell, rectangle: true}},
	} {
		got := s.ContainedRow(term, Point{Row: tc.row, Col: 1})
		if got == nil || got.anchor != tc.want.anchor || got.cursor != tc.want.cursor || !got.rectangle {
			t.Fatalf("rect contained row %d = %+v", tc.row, got)
		}
	}
	if s.ContainedRow(term, Point{Row: 4, Col: 1}) != nil {
		t.Fatal("row outside rect")
	}
}

func TestGhosttySelectionOrdered(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 10})
	s := ghosttySel(term, Point{1, 3}, Point{1, 1}, false)
	if got := s.Ordered(term, OrderForward); got.anchor != (Point{1, 1}) || got.cursor != (Point{1, 3}) {
		t.Fatalf("forward = %+v", got)
	}
	if got := s.Ordered(term, OrderReverse); got.anchor != (Point{1, 3}) || got.cursor != (Point{1, 1}) {
		t.Fatalf("reverse = %+v", got)
	}
	r := ghosttySel(term, Point{1, 3}, Point{3, 1}, true)
	if got := r.Ordered(term, OrderForward); got.anchor != (Point{1, 1}) || got.cursor != (Point{3, 3}) {
		t.Fatalf("rect forward = %+v", got)
	}
}

func TestGhosttySelectionMixedWidthPages(t *testing.T) {
	term := govt.New(govt.Options{Cols: 6, Rows: 3})
	term.WriteString("😀BC\r\nDE😀")
	s := ghosttySel(term, Point{0, 0}, Point{1, 3}, false)
	if got := s.TextTrim(term, false); got != "😀BC\nDE😀" {
		t.Fatalf("text = %q", got)
	}
}
func TestGhosttySelectionContainedRowMixedWidth(t *testing.T) {
	term := govt.New(govt.Options{Cols: 6, Rows: 3})
	term.WriteString("😀BC\r\nDE😀")
	s := ghosttySel(term, Point{0, 0}, Point{1, 2}, false)
	r := s.ContainedRow(term, Point{0, 1})
	if r == nil {
		t.Fatal("no contained row")
	}
	if got := r.TextTrim(term, false); got != "😀BC" {
		t.Fatalf("text = %q", got)
	}
}
