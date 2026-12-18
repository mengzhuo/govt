package render

import (
	"fmt"
	"testing"

	"github.com/mengzhuo/govt"
)

// A link-heavy frame previously rebuilt the whole hyperlink map per capture.
func benchLinkTerminal(n int) *govt.Terminal {
	term := govt.New(govt.Options{Cols: 120, Rows: 40, MaxScrollback: 2000})
	for i := 0; i < n; i++ {
		fmt.Fprintf(term, "\x1b]8;;https://example.com/%d\x1b\\l%d \x1b]8;;\x1b\\", i, i)
	}
	return term
}

func BenchmarkTrackerCaptureLinks(b *testing.B) {
	term := benchLinkTerminal(60)
	var tr Tracker
	b.ReportAllocs()
	for b.Loop() {
		_, _ = term.WriteString("\r")
		_ = tr.Capture(term)
	}
}
