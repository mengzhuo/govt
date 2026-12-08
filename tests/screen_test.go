package govt_test

import . "github.com/mengzhuo/govt"

import (
	"fmt"
	"strings"
	"testing"
)

func screenText(term *Terminal, active bool) string {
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

func TestScreenReadWrite(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 1000})
	term.WriteString("hello, world")
	if got := screenText(term, false); got != "hello, world" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenReadWriteNewline(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 1000})
	term.WriteString("hello\r\nworld")
	if got := screenText(term, false); got != "hello\nworld" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenReadWriteScrollback(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 2, MaxScrollback: 1000})
	term.WriteString("hello\r\nworld\r\ntest")
	if got := screenText(term, false); got != "hello\nworld\ntest" {
		t.Fatalf("all = %q", got)
	}
	if got := screenText(term, true); got != "world\ntest" {
		t.Fatalf("active = %q", got)
	}
}

func TestScreenReadWriteNoScrollbackSmall(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 2, MaxScrollback: -1})
	term.WriteString("hello\r\nworld\r\ntest")
	if got := screenText(term, true); got != "world\ntest" {
		t.Fatalf("active = %q", got)
	}
}

func TestScreenReadWriteNoScrollbackLarge(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 2, MaxScrollback: -1})
	for i := 0; i < 1000; i++ {
		term.WriteString(fmt.Sprintf("%d\r\n", i))
	}
	term.WriteString("1000")
	if got := screenText(term, true); got != "999\n1000" {
		t.Fatalf("active = %q", got)
	}
}
