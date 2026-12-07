package govt

import "testing"

func TestTerminalWriteStringNoAlloc(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 24, MaxScrollback: 64})
	term.WriteString("warmup")
	allocs := testing.AllocsPerRun(100, func() {
		term.WriteString("x")
	})
	if allocs != 0 {
		t.Fatalf("WriteString allocates %.1f objects per call", allocs)
	}
}
