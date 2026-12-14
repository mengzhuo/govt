package search

import (
	"fmt"
	"testing"

	"github.com/mengzhuo/govt"
	"github.com/mengzhuo/govt/render"
)

func benchTerminal() *govt.Terminal {
	term := govt.New(govt.Options{Cols: 120, Rows: 40, MaxScrollback: 2000})
	for i := 0; i < 500; i++ {
		term.WriteString(fmt.Sprintf("line %04d: The quick brown fox jumps over the lazy dog 0123456789\r\n", i))
	}
	return term
}

func BenchmarkFindTerminalMiss(b *testing.B) {
	term := benchTerminal()
	b.ReportAllocs()
	for b.Loop() {
		_ = FindTerminal(term, "zebra", Options{})
	}
}

func BenchmarkFindTerminalHit(b *testing.B) {
	term := benchTerminal()
	b.ReportAllocs()
	for b.Loop() {
		_ = FindTerminal(term, "quick brown", Options{})
	}
}

func BenchmarkFindFrameMiss(b *testing.B) {
	term := benchTerminal()
	frame := render.Capture(term)
	b.ReportAllocs()
	for b.Loop() {
		_ = FindFrame(frame, "zebra", Options{})
	}
}

func BenchmarkFindFrameHit(b *testing.B) {
	term := benchTerminal()
	frame := render.Capture(term)
	b.ReportAllocs()
	for b.Loop() {
		_ = FindFrame(frame, "quick brown", Options{})
	}
}
