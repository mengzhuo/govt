package selection

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func newTerm() *govt.Terminal {
	term := govt.New(govt.Options{Cols: 20, Rows: 3})
	term.WriteString("hello world\r\nsecond line")
	return term
}

func TestCellSelection(t *testing.T) {
	term := newTerm()
	s := New(Point{Row: 0, Col: 1})
	s.Extend(Point{Row: 0, Col: 4})
	if got := s.Text(term); got != "ello" {
		t.Fatalf("cell text = %q", got)
	}
	s = New(Point{Row: 0, Col: 0})
	s.Extend(Point{Row: 1, Col: 3})
	if got := s.Text(term); got != "hello world\nseco" {
		t.Fatalf("multi-row text = %q", got)
	}
}

func TestWordAndLine(t *testing.T) {
	term := newTerm()
	if got := SelectWord(term, Point{Row: 0, Col: 7}).Text(term); got != "world" {
		t.Fatalf("word = %q", got)
	}
	if got := SelectLine(term, Point{Row: 1, Col: 3}).Text(term); got != "second line" {
		t.Fatalf("line = %q", got)
	}
	if got := SelectWord(term, Point{Row: 99, Col: 0}).Text(term); got != "" {
		t.Fatalf("out of range = %q", got)
	}
}

func TestSelectionBranches(t *testing.T) {
	var nilSel *Selection
	if nilSel.Kind() != Cell || nilSel.Range() != (Range{}) || nilSel.Text(newTerm()) != "" {
		t.Fatal("nil selection")
	}
	term := newTerm()
	s := New(Point{Row: 1, Col: 3})
	s.Extend(Point{Row: 0, Col: 1})
	if s.Kind() != Cell {
		t.Fatalf("kind = %v", s.Kind())
	}
	r := s.Range()
	if r.Start.Row != 0 || r.Start.Col != 1 || r.End.Row != 1 || r.End.Col != 3 {
		t.Fatalf("reversed range = %+v", r)
	}
	if got := s.Text(term); got != "ello world\nseco" {
		t.Fatalf("reversed text = %q", got)
	}
	s = SelectWord(term, Point{Row: 0, Col: 5})
	if got := s.TextTrim(term, false); got != " " {
		t.Fatalf("space word = %q", got)
	}
	s = SelectWord(term, Point{Row: 0, Col: 0})
	if got := s.Text(term); got != "hello" {
		t.Fatalf("first word = %q", got)
	}
	if got := SelectLine(term, Point{Row: 99, Col: 0}).Text(term); got != "" {
		t.Fatalf("invalid line = %q", got)
	}
}
