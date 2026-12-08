package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalBlankMoves(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[2J\x1b[3;1HA")
	term.WriteString("\x1b[2;4r\x1b[4;1H\x1bD")
	scr := term.Screen()
	if !scr.Row(0).Blank {
		t.Fatal("row0 not blank")
	}
	if scr.Row(1).Blank {
		t.Fatal("row1 unexpectedly blank")
	}
}
