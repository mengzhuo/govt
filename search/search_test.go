package search

import (
	"testing"

	"github.com/mengzhuo/govt"
	"github.com/mengzhuo/govt/render"
)

func TestFindTerminal(t *testing.T) {
	term := govt.New(govt.Options{Cols: 20, Rows: 3})
	term.WriteString("alpha beta\r\nGamma alpha")
	got := FindTerminal(term, "alpha", Options{})
	if len(got) != 2 {
		t.Fatalf("matches = %+v", got)
	}
	if got[0].Row != 0 || got[0].Col != 0 || got[0].End != 5 || got[0].RowID == 0 {
		t.Fatalf("first = %+v", got[0])
	}
	if got[1].Row != 1 || got[1].Col != 6 {
		t.Fatalf("second = %+v", got[1])
	}
	if got := FindTerminal(term, "GAMMA", Options{}); len(got) != 1 {
		t.Fatalf("case-insensitive = %+v", got)
	}
	if got := FindTerminal(term, "gamma", Options{CaseSensitive: true}); len(got) != 0 {
		t.Fatalf("case-sensitive = %+v", got)
	}
	if got := FindTerminal(term, "", Options{}); got != nil {
		t.Fatalf("empty query = %+v", got)
	}
}

func TestFindFrame(t *testing.T) {
	term := govt.New(govt.Options{Cols: 20, Rows: 3})
	term.WriteString("one two two")
	f := render.Capture(term)
	got := FindFrame(f, "two", Options{})
	if len(got) != 2 {
		t.Fatalf("frame matches = %+v", got)
	}
	if got[0].Row != 0 || got[0].Col != 4 || got[0].End != 7 {
		t.Fatalf("first = %+v", got[0])
	}
}

func TestFindFrameCaseFoldColumns(t *testing.T) {
	f := render.Frame{Rows: []render.Row{{Cells: []govt.Cell{{Rune: '\u212a'}, {Rune: 'x'}}}}}
	got := FindFrame(f, "x", Options{})
	if len(got) != 1 || got[0].Col != 1 || got[0].End != 2 {
		t.Fatalf("x = %+v", got)
	}
	got = FindFrame(f, "k", Options{})
	if len(got) != 1 || got[0].Col != 0 || got[0].End != 1 {
		t.Fatalf("k = %+v", got)
	}
	got = FindFrame(f, "KX", Options{})
	if len(got) != 1 || got[0].Col != 0 || got[0].End != 2 {
		t.Fatalf("KX = %+v", got)
	}
}
