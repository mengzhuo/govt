package govt

import (
	"fmt"
	"testing"
)

func TestHyperlinkSnapshotIsLazy(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 2})
	term.WriteString("\x1b]8;;https://a.example\x1b\\x\x1b]8;;\x1b\\")
	if term.hyperlinks != nil {
		t.Fatal("hyperlink snapshot built when no consumer asked for it")
	}
	first := term.Hyperlinks()
	if len(first) != 1 {
		t.Fatalf("first snapshot = %v", first)
	}
	term.WriteString("\x1b]8;;https://b.example\x1b\\y\x1b]8;;\x1b\\")
	if len(first) != 1 {
		t.Fatalf("invalidation mutated an earlier snapshot: %v", first)
	}
	if term.hyperlinks != nil {
		t.Fatal("hyperlink snapshot cache not invalidated after a link change")
	}
	second := term.Hyperlinks()
	if len(second) != 2 {
		t.Fatalf("second snapshot = %v", second)
	}
}

func TestHyperlinkSlotsAndPruneMarksAreReused(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 2})
	var lastURI string
	for i := 0; i < 4096; i++ {
		lastURI = fmt.Sprintf("https://example.com/%d", i)
		_, _ = term.WriteString("\x1b]8;;" + lastURI + "\x1b\\x\x1b]8;;\x1b\\\r")
	}
	if n := len(term.links); n > hyperlinkSweepInterval+4 {
		t.Fatalf("link slot slice grew to %d after 4096 pruned links", n)
	}
	if term.linkCount > 2 {
		t.Fatalf("live link count = %d, want at most 2", term.linkCount)
	}
	if n := len(term.Hyperlinks()); n > 2 {
		t.Fatalf("hyperlink snapshot retained %d entries", n)
	}
	link := term.Cell(0, 0).Link
	if link == 0 || term.HyperlinkURI(link) != lastURI {
		t.Fatalf("visible link = %d %q, want %q", link, term.HyperlinkURI(link), lastURI)
	}
	if cap(term.linkLive) < len(term.links) {
		t.Fatalf("prune marks backing grew unexpectedly: cap=%d links=%d", cap(term.linkLive), len(term.links))
	}
}
