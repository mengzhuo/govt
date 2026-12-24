package govt

import (
	"strings"
	"testing"
)

func TestClearHistoryKeepsRingCapacity(t *testing.T) {
	term := New(Options{Cols: 120, Rows: 24, MaxScrollback: 100})
	line := strings.Repeat("x", 119) + "\r\n"
	for i := 0; i < 100; i++ {
		term.WriteString(line)
	}
	capBefore := cap(term.primary.scrollback.buf)
	if got := term.primary.scrollback.limit; got != 100 {
		t.Fatalf("ring limit = %d, want 100", got)
	}
	term.ClearHistory()
	if got := term.ScrollbackLen(); got != 0 {
		t.Fatalf("scrollback len = %d", got)
	}
	if got := cap(term.primary.scrollback.buf); got != capBefore {
		t.Fatalf("cache cap after clear = %d, want %d", got, capBefore)
	}
	for i := 0; i < 100; i++ {
		term.WriteString(line)
	}
	if got := cap(term.primary.scrollback.buf); got != capBefore {
		t.Fatalf("cache cap after refill = %d, want %d", got, capBefore)
	}
}

func TestClearHistoryRefillAllocs(t *testing.T) {
	term := New(Options{Cols: 120, Rows: 24, MaxScrollback: 100})
	line := strings.Repeat("x", 119) + "\r\n"
	for i := 0; i < 100; i++ {
		term.WriteString(line)
	}
	allocs := testing.AllocsPerRun(3, func() {
		term.ClearHistory()
		for i := 0; i < 100; i++ {
			term.WriteString(line)
		}
	})
	if allocs != 0 {
		t.Fatalf("clear/refill allocs = %v, want 0", allocs)
	}
}

func TestHistoryRowMetaNoAlloc(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString(strings.Repeat("x\r\n", 20))
	allocs := testing.AllocsPerRun(10, func() {
		_ = term.HistoryRowLen(0)
		_ = term.HistoryRowWrapped(0)
	})
	if allocs != 0 {
		t.Fatalf("row metadata allocs = %v, want 0", allocs)
	}
}

func TestRowPromptNoAlloc(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString(strings.Repeat("x\r\n", 20))
	allocs := testing.AllocsPerRun(10, func() {
		_ = term.RowPrompt(0)
	})
	if allocs != 0 {
		t.Fatalf("RowPrompt allocs = %v, want 0", allocs)
	}
}

func TestReleaseScrollbackDropsRing(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 3, MaxScrollback: 10})
	term.WriteString(strings.Repeat("x\r\n", 20))
	term.ReleaseScrollback()
	if got := cap(term.primary.scrollback.buf); got != 0 {
		t.Fatalf("ring cap after release = %d", got)
	}
	if len(term.primary.spare) != 0 {
		t.Fatalf("spare rows after release = %d", len(term.primary.spare))
	}
}

func TestEraseDisplay3KeepsRingCapacity(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 3, MaxScrollback: 50})
	term.WriteString(strings.Repeat("x\r\n", 40))
	before := cap(term.primary.scrollback.buf)
	term.WriteString("\x1b[3J")
	if got := term.ScrollbackLen(); got != 0 {
		t.Fatalf("scrollback len after 3J = %d", got)
	}
	if got := cap(term.primary.scrollback.buf); got != before {
		t.Fatalf("ring cap after 3J = %d, want %d", got, before)
	}
}

func TestScrollbackBytes(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString("abc\r\ndef\r\nghi\r\njkl\r\nmno\r\n")
	if got := term.ScrollbackBytes(); got != 12 {
		t.Fatalf("scrollback bytes = %d, want 12", got)
	}
	term.ClearHistory()
	if got := term.ScrollbackBytes(); got != 0 {
		t.Fatalf("cleared scrollback bytes = %d", got)
	}
}

func TestSynchronizedOutputCallback(t *testing.T) {
	var got []bool
	term := New(Options{Callbacks: Callbacks{SynchronizedOutput: func(on bool) {
		got = append(got, on)
	}}})
	term.WriteString("\x1b[?2026h")
	term.WriteString("\x1b[?2026l")
	if len(got) != 2 || !got[0] || got[1] {
		t.Fatalf("callback = %v", got)
	}
}

func TestSuppressXTVERSION(t *testing.T) {
	term := New(Options{SuppressXTVERSION: true})
	term.WriteString("\x1bP>|govt\x1b\\")
	if got := term.TakeResponses(); len(got) != 0 {
		t.Fatalf("response = %q", got)
	}
}
