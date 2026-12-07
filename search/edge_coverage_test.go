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
	if got := findRow(0, render.Row{}, "x", Options{}); got != nil {
		t.Fatalf("empty row = %+v", got)
	}

	row := render.Row{Cells: []govt.Cell{
		{Rune: 'A'},
		{Rune: 0},
		{Cont: true},
		{Rune: 'b', Combining: govt.NewGrapheme('\u0301')},
	}}
	text, cols := rowText(row)
	if text != "A b\u0301" || len(cols) != len(text) {
		t.Fatalf("rowText = %q %v", text, cols)
	}
	if got := findRow(0, row, "b", Options{}); len(got) != 1 || got[0].Col != 3 || got[0].End != 4 {
		t.Fatalf("combining match = %+v", got)
	}
	if got := findRow(0, row, "missing", Options{}); got != nil {
		t.Fatalf("missing match = %+v", got)
	}
	if got := FindFrame(render.Frame{Rows: []render.Row{row}}, "a", Options{}); len(got) != 1 {
		t.Fatalf("frame match = %+v", got)
	}
}
