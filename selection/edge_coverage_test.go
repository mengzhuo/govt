package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

type fakeHistory struct {
	rows []govt.RowView
}

func (f fakeHistory) HistoryLen() int { return len(f.rows) }
func (f fakeHistory) HistoryRow(row int) govt.RowView {
	if row < 0 || row >= len(f.rows) {
		return govt.RowView{}
	}
	return f.rows[row]
}
func (f fakeHistory) RowID(row int) uint64 { return uint64(row + 1) }
func (f fakeHistory) Revision() uint64     { return 1 }

func TestSelectionExtraBranches(t *testing.T) {
	var nilSel *Selection
	nilSel.Extend(Point{Row: 1, Col: 2})
	if got := SelectWord(nil, Point{}); got == nil || got.Kind() != Word {
		t.Fatal("nil word selection")
	}
	if got := SelectLine(nil, Point{}); got == nil || got.Kind() != Line {
		t.Fatal("nil line selection")
	}

	rows := []govt.RowView{
		{},
		{Cells: []govt.Cell{
			{Rune: 'a'},
			{},
			{Cont: true},
			{Rune: 'b', Combining: []rune{'\u0301'}},
		}},
	}
	h := fakeHistory{rows: rows}
	if got := SelectWord(h, Point{Row: 1, Col: 0}).Text(h); got != "a" {
		t.Fatalf("word a = %q", got)
	}
	if got := SelectWord(h, Point{Row: 1, Col: 3}).Text(h); got != "b\u0301" {
		t.Fatalf("word b = %q", got)
	}
	if got := SelectLine(h, Point{Row: 0, Col: 0}).Text(h); got != "" {
		t.Fatalf("empty line = %q", got)
	}

	s := &Selection{anchor: Point{Row: 0, Col: -1}, cursor: Point{Row: 1, Col: 99}, kind: Cell}
	if got := s.Text(h); got != "\na b\u0301" {
		t.Fatalf("fake text = %q", got)
	}
	line := &Selection{anchor: Point{Row: 1, Col: 0}, cursor: Point{Row: 1, Col: 99}, kind: Line}
	if got := line.Text(h); got != "a b\u0301" {
		t.Fatalf("line trim = %q", got)
	}
}
