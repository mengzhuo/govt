package historylog

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
)

func historyLogHeapAlloc() uint64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

func TestHistoryLogRetained(t *testing.T) {
	for _, n := range []int{1000, 10000} {
		for _, kind := range []string{"short-ascii", "full-ascii", "rich", "cjk"} {
			t.Run(fmt.Sprintf("%s/%d", kind, n), func(t *testing.T) {
				var log Log
				for range n {
					switch kind {
					case "short-ascii":
						appendLine(t, &log, "x\r\n", Meta{Columns: 3}, nil)
					case "full-ascii":
						appendLine(t, &log, strings.Repeat("x", 120)+"\r\n", Meta{Columns: 122}, nil)
					case "rich":
						text := strings.Repeat("x", 120) + "\r\n"
						spans := []Span{{Style: Style{Attrs: 1}, ByteLen: 122, Columns: 122}}
						appendLine(t, &log, text, Meta{Columns: 122}, spans)
					case "cjk":
						text := strings.Repeat("界", 60) + "\r\n"
						spans := []Span{{ByteLen: 182, Columns: 122, Flags: SpanWide | SpanCont}}
						appendLine(t, &log, text, Meta{Columns: 122}, spans)
					}
				}
				full := historyLogHeapAlloc()
				log.Release()
				released := historyLogHeapAlloc()
				t.Logf("retained after GC = %.3f MiB", float64(full-released)/(1<<20))
			})
		}
	}
}

func BenchmarkHistoryLogColdFill(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("short-ascii/%d", n), func(b *testing.B) {
			var log Log
			b.ReportAllocs()
			for b.Loop() {
				for range n {
					if err := log.AppendLine("x\r\n", Meta{Columns: 3}, nil); err != nil {
						b.Fatal(err)
					}
				}
				log.Release()
			}
		})
	}
}
