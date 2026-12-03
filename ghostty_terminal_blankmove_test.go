package govt

import "testing"

func TestGhosttyTerminalBlankMoves(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[2J\x1b[3;1HA")
	term.WriteString("\x1b[2;4r\x1b[4;1H\x1bD")
	scr := term.Screen()
	if !scr.lines[0].Blank {
		t.Fatal("row0 not blank")
	}
	if scr.lines[1].Blank {
		t.Fatal("row1 unexpectedly blank")
	}
}
