package govt

import (
	"fmt"
	"testing"
)

var oscBenchLinks int

func oscBenchPayloads(n int) []string {
	payloads := make([]string, n)
	for i := range payloads {
		payloads[i] = fmt.Sprintf("\x1b]8;;https://example.com/%d\x1b\\x\x1b]8;;\x1b\\", i)
	}
	return payloads
}

func BenchmarkOSC8UniqueLinks(b *testing.B) {
	for _, n := range []int{64, 256, 1024} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			payloads := oscBenchPayloads(n)
			b.ReportAllocs()
			for b.Loop() {
				term := New(Options{Cols: 20, Rows: 2})
				for _, payload := range payloads {
					_, _ = term.WriteString(payload)
				}
				oscBenchLinks = len(term.Hyperlinks())
			}
		})
	}
}

func BenchmarkHyperlinksAfterInsert(b *testing.B) {
	payloads := oscBenchPayloads(512)
	b.ReportAllocs()
	for b.Loop() {
		term := New(Options{Cols: 20, Rows: 2})
		for i, payload := range payloads {
			_, _ = term.WriteString(payload)
			if i%16 == 15 {
				oscBenchLinks = len(term.Hyperlinks())
			}
		}
	}
}
