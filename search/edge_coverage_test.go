package search

import (
	"testing"

	"github.com/mengzhuo/govt"
	"github.com/mengzhuo/govt/render"
)

func TestSearchEdgeBranches(t *testing.T) {
	if got := FindFrame(render.Frame{}, "x", Options{}); got != nil {
		t.Fatalf("empty frame = %+v", got)
	}
	if got := FindFrame(render.Frame{Rows: []render.Row{{}}}, "", Options{}); got != nil {
		t.Fatalf("empty query = %+v", got)
	}
	if got := FindTerminal(nil, "x", Options{}); got != nil {
		t.Fatalf("nil terminal = %+v", got)
	}
	if got := newRowSearcher("x", Options{}).appendMatches(nil, 0, render.Row{}); got != nil {
		t.Fatalf("empty row = %+v", got)
	}

	row := render.Row{Cells: []govt.Cell{
		{Rune: 'A'},
		{Rune: 0},
		{Cont: true},
		{Rune: 'b', Combining: govt.NewGrapheme('\u0301')},
	}}
	text := appendRowText(nil, row, false)
	if string(text) != "A b\u0301" {
		t.Fatalf("rowText = %q", text)
	}
	if col, ok := columnAt(row, 2, false); !ok || col != 3 {
		t.Fatalf("columnAt = %d %v", col, ok)
	}
	if got := appendRowText(nil, row, true); string(got) != "a b\u0301" {
		t.Fatalf("folded rowText = %q", got)
	}
	if got := newRowSearcher("b", Options{}).appendMatches(nil, 0, row); len(got) != 1 || got[0].Col != 3 || got[0].End != 4 {
		t.Fatalf("combining match = %+v", got)
	}
	if got := newRowSearcher("missing", Options{}).appendMatches(nil, 0, row); got != nil {
		t.Fatalf("missing match = %+v", got)
	}
	if got := FindFrame(render.Frame{Rows: []render.Row{row}}, "a", Options{}); len(got) != 1 {
		t.Fatalf("frame match = %+v", got)
	}
}
