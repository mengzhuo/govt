package govt

import "testing"

// Ghostty: "Tabstops: basic"
func TestGhosttyTabstopsBasic(t *testing.T) {
	var tabs Tabstops
	if tabs.Get(4) {
		t.Fatal("tab initially set")
	}
	tabs.Set(4)
	if !tabs.Get(4) || tabs.Get(3) {
		t.Fatal("set tab")
	}
	tabs.Reset(0)
	if tabs.Get(4) {
		t.Fatal("reset did not clear")
	}
	tabs.Set(4)
	tabs.Unset(4)
	if tabs.Get(4) {
		t.Fatal("unset failed")
	}
	tabs.Unset(4) // no toggle
	if tabs.Get(4) {
		t.Fatal("unset toggled")
	}
}

// Ghostty: "Tabstops: dynamic allocations"
func TestGhosttyTabstopsDynamic(t *testing.T) {
	var tabs Tabstops
	cap := tabs.Capacity()
	tabs.Resize(cap + 5)
	tabs.Set(cap + 4)
	if !tabs.Get(cap+4) || tabs.Get(cap+3) {
		t.Fatal("dynamic stop")
	}
	tabs.Unset(cap + 3)
	if tabs.Get(cap + 3) {
		t.Fatal("dynamic unset toggled")
	}
	tabs.Resize(cap + 9)
	if !tabs.Get(cap + 4) {
		t.Fatal("resize lost stop")
	}
}

// Ghostty: "Tabstops: resize to existing capacity does not allocate"
func TestGhosttyTabstopsResizeExisting(t *testing.T) {
	tabs := NewTabstops(80, 8)
	tabs.Resize(80)
	tabs.Resize(80)
	if !tabs.Get(8) || !tabs.Get(72) {
		t.Fatal("resize lost interval stops")
	}
}

// Ghostty: "Tabstops: interval"
func TestGhosttyTabstopsInterval(t *testing.T) {
	tabs := NewTabstops(80, 4)
	if tabs.Get(0) || !tabs.Get(4) || tabs.Get(5) || !tabs.Get(8) {
		t.Fatal("interval stops")
	}
}

// Ghostty: "Tabstops: interval with zero columns"
func TestGhosttyTabstopsZeroColumns(t *testing.T) {
	tabs := NewTabstops(0, 8)
	if tabs.Cols() != 0 || tabs.Count() != 0 {
		t.Fatalf("cols=%d count=%d", tabs.Cols(), tabs.Count())
	}
}

// Ghostty: "Tabstops: count on 80"
func TestGhosttyTabstopsCount80(t *testing.T) {
	tabs := NewTabstops(80, 8)
	if got := tabs.Count(); got != 9 {
		t.Fatalf("count = %d", got)
	}
}

// Ghostty: "Tabstops: resize alloc failure preserves state" is an allocator
// fault-injection test for the Zig implementation. Go slices cannot inject
// allocator failure here; Resize preservation is covered by the dynamic test.
func TestGhosttyTabstopsResizeFailure(t *testing.T) {
	tabs := NewTabstops(20, 8)
	tabs.Unset(8)
	tabs.Set(3)
	tabs.SetAllocFailure(func() bool { return true })
	tabs.Resize(100)
	if tabs.Cols() != 20 {
		t.Fatalf("cols = %d", tabs.Cols())
	}
	if !tabs.Get(3) {
		t.Fatal("stop 3 lost")
	}
	tabs.SetAllocFailure(nil)
	tabs.Resize(100)
	if tabs.Cols() != 100 {
		t.Fatalf("cols = %d", tabs.Cols())
	}
}

func TestGhosttyTabstopsTerminal(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 2})
	term.WriteString("a\tb")
	if got := term.Screen().Cursor().X; got != 9 {
		t.Fatalf("tab cursor = %d", got)
	}
	term.WriteString("\x1b[3g") // clear all
	term.WriteString("\r\t")
	if got := term.Screen().Cursor().X; got != 79 {
		t.Fatalf("cleared tab cursor = %d", got)
	}
	term.WriteString("\r\x1b[4G\x1bH") // HTS at col 4
	term.WriteString("\x1b[3g")        // clear all
	term.WriteString("\r\x1b[1G\t")
	if got := term.Screen().Cursor().X; got != 79 {
		t.Fatalf("clear after HTS cursor = %d", got)
	}
}
