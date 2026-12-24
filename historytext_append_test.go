package govt

import (
	"strings"
	"testing"
)

func TestAppendHistoryTextMatchesRows(t *testing.T) {
	term := benchHistoryTerminal(150)
	var want strings.Builder
	for i := range term.HistoryLen() {
		if i > 0 {
			want.WriteByte('\n')
		}
		want.WriteString(term.HistoryRowText(i))
	}
	if got := string(term.AppendHistoryText(nil)); got != want.String() {
		t.Fatalf("AppendHistoryText length %d, want %d", len(got), want.Len())
	}
	buf := make([]byte, 0, want.Len()+16)
	allocs := testing.AllocsPerRun(3, func() {
		buf = term.AppendHistoryText(buf[:0])
	})
	if allocs != 0 {
		t.Fatalf("AppendHistoryText with sufficient dst capacity allocs = %v, want 0", allocs)
	}
}
