package govt

import (
	"slices"
	"strings"
	"testing"
)

func sameHistoryCell(a, b Cell) bool {
	return a.Style == b.Style && a.Rune == b.Rune && a.Link == b.Link &&
		a.Semantic == b.Semantic && a.Protected == b.Protected &&
		a.Wide == b.Wide && a.Cont == b.Cont &&
		slices.Equal(a.CombiningRunes(), b.CombiningRunes())
}

func TestHistoryDirectReadsMatchDecodedRows(t *testing.T) {
	term := New(Options{Cols: 30, Rows: 3, MaxScrollback: 100})
	term.WriteString("plain ascii\r\n")
	term.WriteString("\x1b[1;38;5;196mstyled red\x1b[0m\r\n")
	term.WriteString(strings.Repeat("界", 12) + "\r\n")
	term.WriteString("e\u0301\u0302 combining\r\n")
	term.WriteString("\x1b]8;;https://example.com/path\x07linked\x1b]8;;\x07\r\n")
	term.WriteString(strings.Repeat("wrap me please ", 7) + "\r\n")
	term.WriteString("\x1b[44m\x1b[K\x1b[0m\r\n")
	term.WriteString("last line\r\n")
	s := term.primary
	if s.scrollback.Len() < 8 {
		t.Fatalf("scrollback len = %d, need multiple encoded rows", s.scrollback.Len())
	}
	for i := 0; i < s.scrollback.Len(); i++ {
		row := decodeHistoryRow(&s.scrollback.log, i)
		if got, want := s.lockedHistoryRowText(i), rowText(row); got != want {
			t.Fatalf("HistoryRowText(%d) = %q, want %q", i, got, want)
		}
		if got := historyRowTextLen(&s.scrollback.log, i); got != len(rowText(row)) {
			t.Fatalf("historyRowTextLen(%d) = %d, want %d", i, got, len(rowText(row)))
		}
		if got, want := s.lockedScrollbackLine(i), rowText(row); got != want {
			t.Fatalf("ScrollbackLine(%d) = %q, want %q", i, got, want)
		}
		if got := term.lockedHistoryRowLen(i); got != len(row.Cells) {
			t.Fatalf("HistoryRowLen(%d) = %d, want %d", i, got, len(row.Cells))
		}
		for col := 0; col < len(row.Cells); col++ {
			if got := s.lockedHistoryCell(i, col); !sameHistoryCell(got, row.Cells[col]) {
				t.Fatalf("HistoryCell(%d,%d) = %+v, want %+v", i, col, got, row.Cells[col])
			}
			if got := s.lockedScrollbackCell(i, col); !sameHistoryCell(got, row.Cells[col]) {
				t.Fatalf("ScrollbackCell(%d,%d) = %+v, want %+v", i, col, got, row.Cells[col])
			}
		}
	}
}

func TestColdHistoryCellAndBytesNoDenseAlloc(t *testing.T) {
	term := benchHistoryTerminal(250)
	if term.ScrollbackLen() < 100 {
		t.Fatalf("scrollback len = %d, need a cold history", term.ScrollbackLen())
	}
	allocs := testing.AllocsPerRun(2, func() {
		n := term.ScrollbackLen()
		total := 0
		for i := 0; i < n; i++ {
			total += int(term.HistoryCell(i, 10).Rune)
		}
		benchHistorySink = total + term.ScrollbackBytes()
	})
	if allocs != 0 {
		t.Fatalf("cold single-cell/byte reads allocs = %v, want 0", allocs)
	}
}

func TestHistoryRowTextColdSingleAlloc(t *testing.T) {
	term := benchHistoryTerminal(250)
	if term.ScrollbackLen() < 100 {
		t.Fatalf("scrollback len = %d, need a cold history", term.ScrollbackLen())
	}
	var got string
	allocs := testing.AllocsPerRun(20, func() {
		got = term.HistoryRowText(0)
	})
	if got == "" {
		t.Fatal("empty cold row text")
	}
	if allocs > 1 {
		t.Fatalf("cold HistoryRowText allocs = %v, want at most one string allocation", allocs)
	}
}
