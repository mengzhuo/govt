package govt

import (
	"fmt"
	"testing"
)

func TestHistoryRowRefMultipleBorrowsSurviveCacheEviction(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 3, MaxScrollback: 128})
	for i := range 100 {
		_, _ = term.WriteString(fmt.Sprintf("row %03d\r\n", i))
	}
	if got := term.primary.scrollback.Len(); got <= rowRingCacheSize {
		t.Fatalf("scrollback len = %d, need more rows than the cache", got)
	}
	a := term.HistoryRowRef(0)
	b := term.HistoryRowRef(rowRingCacheSize)
	if got := a.Text(); got != "row 000" {
		t.Fatalf("first borrowed row after cache slot reuse = %q", got)
	}
	if got := b.Text(); got != "row 032" {
		t.Fatalf("second borrowed row = %q", got)
	}
	if len(a.Cells) != 20 || len(b.Cells) != 20 {
		t.Fatalf("borrowed widths = %d, %d", len(a.Cells), len(b.Cells))
	}
}

func TestHistoryRowCopySurvivesMutation(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 3, MaxScrollback: 128})
	for i := range 80 {
		_, _ = term.WriteString(fmt.Sprintf("copy %03d\r\n", i))
	}
	row := term.HistoryRow(10)
	want := row.Text()
	term.WriteString("changed\r\n")
	term.Resize(30, 3)
	if got := row.Text(); got != want {
		t.Fatalf("owned history row changed after mutation: %q, want %q", got, want)
	}
}

func TestReadViewHistoryRowIntoScratchIsReused(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 3, MaxScrollback: 128})
	for i := range 50 {
		_, _ = term.WriteString(fmt.Sprintf("row %03d\r\n", i))
	}
	term.WithReadView(func(v ReadView) {
		first, scratch := v.HistoryRowInto(0, nil)
		firstText := first.Text()
		second, _ := v.HistoryRowInto(1, scratch)
		if len(first.Cells) == 0 || len(second.Cells) == 0 || &first.Cells[0] != &second.Cells[0] {
			t.Fatalf("HistoryRowInto did not reuse the caller scratch")
		}
		if firstText == second.Text() {
			t.Fatalf("fixture rows should differ to observe scratch reuse")
		}
		if first.Text() != second.Text() {
			t.Fatalf("reused scratch did not invalidate the earlier view")
		}
	})
}
