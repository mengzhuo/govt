package govt

import (
	"fmt"
	"strings"
	"testing"
)

func ghosttyScreenText(term *Terminal, active bool) string {
	start := 0
	if active {
		start = term.TopHistoryRow()
	}
	var rows []string
	for i := start; i < term.HistoryLen(); i++ {
		rows = append(rows, term.HistoryRow(i).Text())
	}
	for len(rows) > 0 && rows[len(rows)-1] == "" {
		rows = rows[:len(rows)-1]
	}
	return strings.Join(rows, "\n")
}

func TestGhosttyScreenReadWrite(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 1000})
	term.WriteString("hello, world")
	if got := ghosttyScreenText(term, false); got != "hello, world" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenReadWriteNewline(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 1000})
	term.WriteString("hello\r\nworld")
	if got := ghosttyScreenText(term, false); got != "hello\nworld" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenReadWriteScrollback(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 2, MaxScrollback: 1000})
	term.WriteString("hello\r\nworld\r\ntest")
	if got := ghosttyScreenText(term, false); got != "hello\nworld\ntest" {
		t.Fatalf("all = %q", got)
	}
	if got := ghosttyScreenText(term, true); got != "world\ntest" {
		t.Fatalf("active = %q", got)
	}
}

func TestGhosttyScreenReadWriteNoScrollbackSmall(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 2, MaxScrollback: -1})
	term.WriteString("hello\r\nworld\r\ntest")
	if got := ghosttyScreenText(term, true); got != "world\ntest" {
		t.Fatalf("active = %q", got)
	}
}

func TestGhosttyScreenReadWriteNoScrollbackLarge(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 2, MaxScrollback: -1})
	for i := 0; i < 1000; i++ {
		term.WriteString(fmt.Sprintf("%d\r\n", i))
	}
	term.WriteString("1000")
	if got := ghosttyScreenText(term, true); got != "999\n1000" {
		t.Fatalf("active = %q", got)
	}
}
