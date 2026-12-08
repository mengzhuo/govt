package govt_test

import (
	"testing"

	. "github.com/mengzhuo/govt"
)

func newTest(cols, rows int) *Terminal {
	return New(Options{Cols: cols, Rows: rows, MaxScrollback: 100})
}

func feedTerm(t *Terminal, s string) { _, _ = t.WriteString(s) }

func wantLine(t *testing.T, term *Terminal, y int, want string) {
	t.Helper()
	if got := term.Screen().Line(y); got != want {
		t.Fatalf("line %d = %q, want %q (screen=%q)", y, got, want, term.PlainText())
	}
}

func findHistoryRow(t *testing.T, term *Terminal, want string) int {
	t.Helper()
	for i := 0; i < term.HistoryLen(); i++ {
		if term.HistoryRow(i).Text() == want {
			return i
		}
	}
	t.Fatalf("history row %q not found in %d rows", want, term.HistoryLen())
	return -1
}
