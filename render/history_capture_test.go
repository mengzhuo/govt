package render

import (
	"strings"
	"testing"

	"github.com/mengzhuo/govt"
)

func TestFrameBufferCaptureDeepHistoryNoAllocs(t *testing.T) {
	term := govt.New(govt.Options{Cols: 120, Rows: 40, MaxScrollback: 500})
	line := strings.Repeat("abcdefghij", 11) + "\r\n"
	for range 300 {
		_, _ = term.WriteString(line)
	}
	if term.ScrollbackLen() < 100 {
		t.Fatalf("scrollback len = %d, need more rows than the decode cache", term.ScrollbackLen())
	}
	var b FrameBuffer
	_ = b.Capture(term)
	allocs := testing.AllocsPerRun(3, func() {
		_ = b.Capture(term)
	})
	if allocs != 0 {
		t.Fatalf("deep-history FrameBuffer.Capture allocs = %v, want 0", allocs)
	}
}
