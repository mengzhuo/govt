package govt

import (
	"fmt"
	"strings"
	"testing"
)

func TestAppendPlainASCIIRejectsNonDefaultCells(t *testing.T) {
	good := []Cell{{Rune: 'a'}, {Rune: 'b'}, {Rune: ' '}}
	var c historyRowCodec
	if !c.appendPlainASCII(good) || string(c.text) != "ab " || len(c.spans) != 0 {
		t.Fatalf("plain row: ok? text=%q spans=%d", c.text, len(c.spans))
	}
	bad := []struct {
		name string
		cell Cell
	}{
		{"combining", Cell{Rune: 'a', Combining: NewGrapheme('\u0301')}},
		{"style", Cell{Rune: 'a', Style: Style{FG: PaletteColor(1)}}},
		{"link", Cell{Rune: 'a', Link: 1}},
		{"semantic", Cell{Rune: 'a', Semantic: SemanticPrompt}},
		{"protected", Cell{Rune: 'a', Protected: true}},
		{"wide", Cell{Rune: 'a', Wide: true}},
		{"continuation", Cell{Rune: 'a', Cont: true}},
		{"zero rune", Cell{}},
		{"non-ascii", Cell{Rune: 0x4e16}},
	}
	for _, tc := range bad {
		var c historyRowCodec
		if c.appendPlainASCII([]Cell{tc.cell}) {
			t.Fatalf("%s cell was accepted by plain ASCII fast path", tc.name)
		}
		if len(c.text) != 0 {
			t.Fatalf("%s cell left %d text bytes after rejection", tc.name, len(c.text))
		}
	}
}

func TestHistoryRowMetadataColdNoAlloc(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 512})
	for i := range 300 {
		_, _ = term.WriteString(fmt.Sprintf("history row %03d\r\n", i))
	}
	if term.ScrollbackLen() < 100 {
		t.Fatalf("scrollback len = %d, need a cold history", term.ScrollbackLen())
	}
	allocs := testing.AllocsPerRun(3, func() {
		for i := range term.HistoryLen() {
			_ = term.HistoryRowLen(i)
			_ = term.HistoryRowWrapped(i)
			_ = term.RowID(i)
			_ = term.RowPrompt(i)
		}
	})
	if allocs != 0 {
		t.Fatalf("cold metadata allocs = %v, want 0", allocs)
	}
}

func TestReadViewHistoryRowIntoReuse(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 512})
	for i := range 260 {
		_, _ = term.WriteString(fmt.Sprintf("row %03d: %s\r\n", i, strings.Repeat("x", i%17)))
	}
	want := make([]string, term.HistoryLen())
	for i := range want {
		want[i] = term.HistoryRow(i).Text()
	}
	term.WithReadView(func(v ReadView) {
		var scratch []Cell
		for i := range want {
			rv, next := v.HistoryRowInto(i, scratch)
			scratch = next
			if got := rv.Text(); got != want[i] {
				t.Fatalf("row %d = %q, want %q", i, got, want[i])
			}
		}
	})
}
