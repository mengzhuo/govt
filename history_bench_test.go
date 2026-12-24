package govt

import (
	"fmt"
	"testing"
)

var benchHistorySink int

func benchHistoryTerminal(lines int) *Terminal {
	term := New(Options{Cols: 120, Rows: 40, MaxScrollback: 4000})
	for i := 0; i < lines; i++ {
		_, _ = term.WriteString(fmt.Sprintf("line %05d: the quick brown fox jumps over the lazy dog 0123456789\r\n", i))
	}
	return term
}

func BenchmarkHistoryRowText2000(b *testing.B) {
	term := benchHistoryTerminal(2000)
	b.ReportAllocs()
	n := term.HistoryLen()
	for b.Loop() {
		total := 0
		for i := 0; i < n; i++ {
			total += len(term.HistoryRowText(i))
		}
		benchHistorySink = total
	}
}

func BenchmarkAppendHistoryText2000(b *testing.B) {
	term := benchHistoryTerminal(2000)
	buf := make([]byte, 0, 1<<20)
	b.ReportAllocs()
	for b.Loop() {
		buf = term.AppendHistoryText(buf[:0])
		benchHistorySink = len(buf)
	}
}

func BenchmarkHistoryCell2000(b *testing.B) {
	term := benchHistoryTerminal(2000)
	b.ReportAllocs()
	n := term.HistoryLen()
	for b.Loop() {
		total := 0
		for i := 0; i < n; i++ {
			total += int(term.HistoryCell(i, 10).Rune)
		}
		benchHistorySink = total
	}
}

func BenchmarkScrollbackBytes2000(b *testing.B) {
	term := benchHistoryTerminal(2000)
	b.ReportAllocs()
	for b.Loop() {
		benchHistorySink = term.ScrollbackBytes()
	}
}

func BenchmarkReflowHistory2000(b *testing.B) {
	term := benchHistoryTerminal(2000)
	b.ReportAllocs()
	for b.Loop() {
		term.Resize(100, 40)
		term.Resize(120, 40)
	}
}
