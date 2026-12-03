package govt

import "testing"

func TestGhosttyTerminalProtectedBlankErase(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[2J")
	term.SetProtectedMode(ProtectedISO)
	term.SetProtectedMode(ProtectedOff)
	term.WriteString("\x1b[2;3H\x1b[2X\x1b[K\x1b[J")
	for y := 0; y < 3; y++ {
		if !term.Screen().lines[y].Blank {
			t.Fatalf("row %d not blank", y)
		}
	}
}
