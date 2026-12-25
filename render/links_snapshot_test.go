package render

import (
	"fmt"
	"testing"

	"github.com/mengzhuo/govt"
)

func TestFrameHyperlinksOnlyReferencedIDs(t *testing.T) {
	term := govt.New(govt.Options{Cols: 20, Rows: 3, MaxScrollback: 100})
	for i := 0; i < 30; i++ {
		fmt.Fprintf(term, "\x1b]8;;https://example.com/%d\x1b\\link %d\x1b]8;;\x1b\\\r\n", i, i)
	}
	frame := Capture(term) // fresh terminal: no full snapshot cache is warm yet
	all := term.Hyperlinks()
	if len(frame.Hyperlinks) == 0 || len(frame.Hyperlinks) >= len(all) {
		t.Fatalf("frame links=%d all=%d, want a visible-only subset", len(frame.Hyperlinks), len(all))
	}
	for _, row := range frame.Rows {
		for _, c := range row.Cells {
			if c.Link != 0 && frame.Hyperlinks[c.Link] == "" {
				t.Fatalf("visible link %d missing from frame snapshot", c.Link)
			}
		}
	}
}
