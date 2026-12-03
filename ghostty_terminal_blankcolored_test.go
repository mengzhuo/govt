package govt

import "testing"

func TestGhosttyTerminalBlankColoredCells(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[2J")
	if !term.Screen().lines[0].Blank {
		t.Fatal("initial row not blank")
	}
	term.WriteString("\x1b[48:2::255:0:0m\x1b[1;2H\x1b[2X")
	if term.Screen().lines[0].Blank {
		t.Fatal("colored erase left row blank")
	}
	term.WriteString("\x1b[2;1H\x1b[K")
	if term.Screen().lines[1].Blank {
		t.Fatal("colored eraseLine left row blank")
	}
	term.WriteString("\x1b[0m\x1b[2K")
	if !term.Screen().lines[1].Blank {
		t.Fatal("default eraseLine did not restore blank")
	}
}
