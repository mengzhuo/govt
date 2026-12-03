package govt

import "testing"

func TestGhosttyTerminalInsertLinesDirty(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ClearDirty()
	term.WriteString("\x1b[2;1H\x1b[2L")
	for y := 1; y < 5; y++ {
		if !term.IsDirty(y) {
			t.Fatalf("row %d clean", y)
		}
	}
}

func TestGhosttyTerminalDeleteLinesDirty(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ClearDirty()
	term.WriteString("\x1b[2;1H\x1b[2M")
	for y := 1; y < 5; y++ {
		if !term.IsDirty(y) {
			t.Fatalf("row %d clean", y)
		}
	}
}
