package govt

import "testing"

func TestGhosttyTerminalEraseBlankRowWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	scr := term.Screen()
	scr.eraseDisplay(2, scr.eraseStyle())
	scr.lines[1].Wrapped = true
	scr.setCursor(2, 1)
	scr.cursor.PendingWrap = true
	scr.eraseLine(1, scr.eraseStyle())
	if !scr.lines[1].Wrapped {
		t.Fatal("erase left reset wrap")
	}
	if scr.cursor.PendingWrap {
		t.Fatal("pending wrap not cleared")
	}
	scr.eraseLine(0, scr.eraseStyle())
	if scr.lines[1].Wrapped {
		t.Fatal("erase right kept wrap")
	}
}
