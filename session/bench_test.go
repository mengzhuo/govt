package session

import (
	"testing"

	"github.com/mengzhuo/govt"
	"github.com/mengzhuo/govt/render"
)

func benchTerminal() *govt.Terminal {
	term := govt.New(govt.Options{Cols: 120, Rows: 40, MaxScrollback: 2000})
	for y := 0; y < 40; y++ {
		term.WriteString("The quick brown fox jumps over the lazy dog. 0123456789\r\n")
	}
	return term
}

func BenchmarkWriteWithSubscriber(b *testing.B) {
	s := New(benchTerminal())
	defer s.Close()
	cancel := s.Subscribe(func(render.Frame) {})
	defer cancel()
	b.ReportAllocs()
	for b.Loop() {
		_, _ = s.WriteString("\rhello")
	}
}

func BenchmarkSnapshot(b *testing.B) {
	s := New(benchTerminal())
	defer s.Close()
	b.ReportAllocs()
	for b.Loop() {
		_ = s.Snapshot()
	}
}
