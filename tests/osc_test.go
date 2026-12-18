package govt_test

import . "github.com/mengzhuo/govt"

import (
	"fmt"
	"testing"
)

// Ghostty: "Parser end with CAN or SUB cancels the command"
func TestOSCCancel(t *testing.T) {
	h := &capture{}
	p := NewParser(h)
	p.WriteString("\x1b]2;title\x18")
	if len(h.osc) != 0 {
		t.Fatalf("CAN OSC = %v", h.osc)
	}
	p.WriteString("\x1b]52;c;Zm9v\x1a")
	if len(h.osc) != 0 {
		t.Fatalf("SUB OSC = %v", h.osc)
	}
	p.WriteString("\x1b]2;title\x07")
	if len(h.osc) != 1 || h.osc[0] != "2;title" {
		t.Fatalf("recovered OSC = %v", h.osc)
	}
}

// Ghostty: "Parser allocating captures have a hard limit"
func TestOSCHardLimit(t *testing.T) {
	h := &capture{}
	p := NewParser(h)
	p.SetMaxOSC(8)
	p.WriteString("\x1b]52;")
	p.WriteString("abcdefghij")
	p.Write([]byte{0x07})
	if len(h.osc) != 0 {
		t.Fatalf("overflow OSC = %v", h.osc)
	}
	if p.State() != StateGround {
		t.Fatalf("state = %v", p.State())
	}
}

// Ghostty: "Parser nextSlice allocating captures have a hard limit"
func TestOSCSplitHardLimit(t *testing.T) {
	h := &capture{}
	p := NewParser(h)
	p.SetMaxOSC(8)
	parts := []string{"\x1b]52;", "abc", "def", "ghij", "\x07"}
	for _, part := range parts {
		p.WriteString(part)
	}
	if len(h.osc) != 0 {
		t.Fatalf("overflow OSC = %v", h.osc)
	}
}

// Ghostty: "Parser nextSlice overflowing slice is truncated at the limit"
func TestOSCOverflowTruncated(t *testing.T) {
	h := &capture{}
	p := NewParser(h)
	p.SetMaxOSC(4)
	p.WriteString("\x1b]52;abcdef\x07")
	if len(h.osc) != 0 {
		t.Fatalf("overflow OSC = %v", h.osc)
	}
	p.WriteString("\x1b]2;ok\x07")
	if len(h.osc) != 1 || h.osc[0] != "2;ok" {
		t.Fatalf("recovery OSC = %v", h.osc)
	}
}

// Ghostty: "Parser nextSlice matches per-byte parsing"
func TestOSCSplitMatches(t *testing.T) {
	input := "\x1b]52;c;aGVsbG8=\x07"
	var want []string
	for split := 0; split <= len(input); split++ {
		h := &capture{}
		p := NewParser(h)
		p.WriteString(input[:split])
		p.WriteString(input[split:])
		if len(h.osc) != 1 {
			t.Fatalf("split %d: osc = %v", split, h.osc)
		}
		if want == nil {
			want = h.osc
		} else if h.osc[0] != want[0] {
			t.Fatalf("split %d: %q != %q", split, h.osc[0], want[0])
		}
	}
}

// Ghostty: "Parser allocating capture limit includes parser-added bytes"
func TestOSCLimitIncludesPrefix(t *testing.T) {
	h := &capture{}
	p := NewParser(h)
	p.SetMaxOSC(4)
	p.WriteString("\x1b]52;abcd\x07")
	if len(h.osc) != 0 {
		t.Fatalf("limit OSC = %v", h.osc)
	}
}

// Parser Reset keeps a configured OSC limit.
func TestOSCLimitSurvivesReset(t *testing.T) {
	h := &capture{}
	p := NewParser(h)
	p.SetMaxOSC(8)
	p.Reset()
	p.WriteString("\x1b]52;abcdefghij\x07")
	if len(h.osc) != 0 {
		t.Fatalf("overflow after reset = %v", h.osc)
	}
	p.WriteString("\x1b]2;ok\x07")
	if len(h.osc) != 1 || h.osc[0] != "2;ok" {
		t.Fatalf("recovery after reset = %v", h.osc)
	}
}

// Unreferenced OSC 8 links are swept once the table grows past an interval.
func TestHyperlinkTablePrunesUnreferenced(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 2})
	var lastURI string
	for i := 0; i < 2048; i++ {
		lastURI = fmt.Sprintf("https://example.com/%d", i)
		term.WriteString("\x1b]8;;" + lastURI + "\x1b\\x\x1b]8;;\x1b\\\r")
	}
	if n := len(term.Hyperlinks()); n > 2 {
		t.Fatalf("hyperlink table retained %d entries", n)
	}
	link := term.Cell(0, 0).Link
	if link == 0 || term.HyperlinkURI(link) != lastURI {
		t.Fatalf("visible link = %d %q, want %q", link, term.HyperlinkURI(link), lastURI)
	}
}

// Hyperlink snapshots are shared until the link table changes.
func TestHyperlinkSnapshotInvalidates(t *testing.T) {
	term := New(Options{Cols: 20, Rows: 2})
	term.WriteString("\x1b]8;;https://a.example\x1b\\x\x1b]8;;\x1b\\")
	first := term.Hyperlinks()
	if len(first) != 1 {
		t.Fatalf("first snapshot = %v", first)
	}
	term.WriteString("\x1b]8;;https://b.example\x1b\\y\x1b]8;;\x1b\\")
	second := term.Hyperlinks()
	if len(second) != 2 || len(first) != 1 {
		t.Fatalf("snapshots: first=%v second=%v", first, second)
	}
	term.Reset()
	if got := term.Hyperlinks(); got != nil {
		t.Fatalf("reset links = %v", got)
	}
}

// Reusing an OSC 8 id with a different URI must not alias the old target.
func TestHyperlinkIDDifferentURI(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2})
	term.WriteString("\x1b]8;id=x;https://first\x1b\\A\x1b]8;;\x1b\\")
	term.WriteString("\x1b]8;id=x;https://second\x1b\\B\x1b]8;;\x1b\\")
	a := term.Cell(0, 0).Link
	b := term.Cell(1, 0).Link
	if a == 0 || b == 0 || a == b {
		t.Fatalf("links = %d %d, want distinct ids", a, b)
	}
	if got := term.HyperlinkURI(a); got != "https://first" {
		t.Fatalf("cell A uri = %q", got)
	}
	if got := term.HyperlinkURI(b); got != "https://second" {
		t.Fatalf("cell B uri = %q", got)
	}
	// Same id and same URI still deduplicates.
	term.WriteString("\x1b]8;id=x;https://second\x1b\\C\x1b]8;;\x1b\\")
	if c := term.Cell(2, 0).Link; c != b {
		t.Fatalf("same id+uri link = %d, want reuse of %d", c, b)
	}
}
