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
			{Rune: 'b', Combining: govt.NewGrapheme('\u0301')},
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

func rowWith(term *govt.Terminal, want string) int {
	for i := 0; i < term.HistoryLen(); i++ {
		if term.HistoryRow(i).Text() == want {
			return i
		}
	}
	return -1
}

func TestSelectionBindsRowID(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 3, MaxScrollback: 5})
	term.WriteString("alpha\r\nbeta\r\ngamma")
	b, g := rowWith(term, "beta"), rowWith(term, "gamma")
	if b < 0 || g < 0 {
		t.Fatal("rows missing")
	}
	s := NewAt(term, Point{Row: b, Col: 0})
	s.ExtendAt(term, Point{Row: g, Col: 2})
	if got := s.Text(term); got != "beta\ngam" {
		t.Fatalf("bound text = %q", got)
	}
	if s.Revision() == 0 || s.Stale(term) {
		t.Fatal("unexpected revision state")
	}
	for i := 0; i < 6; i++ {
		term.WriteString("\r\nnext")
	}
	if !s.Stale(term) {
		t.Fatal("selection not stale after output")
	}
	if got := s.Text(term); got != "beta\ngam" {
		t.Fatalf("text after scroll = %q", got)
	}
	r, ok := s.Resolve(term)
	if !ok || r.Start.Row == b || term.HistoryRow(r.Start.Row).Text() != "beta" {
		t.Fatalf("resolved = %+v %v", r, ok)
	}

	wordTerm := govt.New(govt.Options{Cols: 10, Rows: 3, MaxScrollback: 5})
	wordTerm.WriteString("alpha\r\nbeta\r\ngamma")
	word := SelectWord(wordTerm, Point{Row: rowWith(wordTerm, "beta"), Col: 1})
	if got := word.Text(wordTerm); got != "beta" {
		t.Fatalf("word = %q", got)
	}
	wordTerm.WriteString("\r\nmore")
	if got := word.Text(wordTerm); got != "beta" {
		t.Fatalf("word after output = %q", got)
	}
}

func TestSelectionEviction(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 2, MaxScrollback: 1})
	term.WriteString("old\r\nline")
	row := rowWith(term, "old")
	s := NewAt(term, Point{Row: row, Col: 0})
	for i := 0; i < 8; i++ {
		term.WriteString("\r\nx")
	}
	if _, ok := s.Resolve(term); ok {
		t.Fatal("evicted row still resolves")
	}
	if got := s.Text(term); got != "" {
		t.Fatalf("evicted text = %q", got)
	}
}

func TestSelectionReflow(t *testing.T) {
	term := govt.New(govt.Options{Cols: 10, Rows: 2})
	term.WriteString("abcdefghijklmno")
	s := NewAt(term, Point{Row: 0, Col: 0})
	s.ExtendAt(term, Point{Row: 0, Col: 9})
	if got := s.Text(term); got != "abcdefghij" {
		t.Fatalf("initial = %q", got)
	}
	term.Resize(5, 2)
	r, ok := s.Resolve(term)
	if !ok || r.End.Row != 1 || r.End.Col != 4 {
		t.Fatalf("resolved after reflow = %+v %v", r, ok)
	}
	if got := s.Text(term); got != "abcdefghij" {
		t.Fatalf("reflow text = %q", got)
	}
}
