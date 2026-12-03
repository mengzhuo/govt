package govt

import "testing"

// Ghostty: "Parser end with CAN or SUB cancels the command"
func TestGhosttyOSCCancel(t *testing.T) {
	h := &ghosttyCapture{}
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
func TestGhosttyOSCHardLimit(t *testing.T) {
	h := &ghosttyCapture{}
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
func TestGhosttyOSCSplitHardLimit(t *testing.T) {
	h := &ghosttyCapture{}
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
func TestGhosttyOSCOverflowTruncated(t *testing.T) {
	h := &ghosttyCapture{}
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
func TestGhosttyOSCSplitMatches(t *testing.T) {
	input := "\x1b]52;c;aGVsbG8=\x07"
	var want []string
	for split := 0; split <= len(input); split++ {
		h := &ghosttyCapture{}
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
func TestGhosttyOSCLimitIncludesPrefix(t *testing.T) {
	h := &ghosttyCapture{}
	p := NewParser(h)
	p.SetMaxOSC(4)
	p.WriteString("\x1b]52;abcd\x07")
	if len(h.osc) != 0 {
		t.Fatalf("limit OSC = %v", h.osc)
	}
}
