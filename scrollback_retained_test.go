package govt

import (
	"bytes"
	"fmt"
	"runtime"
	"strings"
	"testing"
)

func retainedHeap() uint64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

func TestScrollbackRetained(t *testing.T) {
	for _, n := range []int{1000, 10000} {
		for _, fx := range []struct{ name, line string }{
			{"short-ascii", "x\r\n"},
			{"full-ascii", strings.Repeat("x", 120) + "\r\n"},
			{"rich", strings.Repeat("\x1b[38;5;1m\x1b[48;5;2mx", 12) + "\x1b[0m\r\n"},
			{"cjk", strings.Repeat("界", 60) + "\r\n"},
		} {
			t.Run(fmt.Sprintf("%s/%d", fx.name, n), func(t *testing.T) {
				term := New(Options{Cols: 120, Rows: 40, MaxScrollback: n})
				_, _ = term.Write(bytes.Repeat([]byte("\r\n"), 39))
				_, _ = term.Write(bytes.Repeat([]byte(fx.line), n))
				full := retainedHeap()
				term.ReleaseScrollback()
				released := retainedHeap()
				t.Logf("retained = %.3f MiB", float64(full-released)/(1<<20))
			})
		}
	}
}
