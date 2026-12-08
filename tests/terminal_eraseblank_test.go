package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalEraseBlankRowWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	scr := term.Screen()
	scr.EraseDisplay(2, scr.EraseStyle(), false)
	scr.Row(1).Wrapped = true
	scr.SetCursor(2, 1)
	scr.SetCursorPendingWrap(true)
	scr.EraseLine(1, scr.EraseStyle(), false)
	if !scr.Row(1).Wrapped {
		t.Fatal("erase left reset wrap")
	}
	if scr.Cursor().PendingWrap {
		t.Fatal("pending wrap not cleared")
	}
	scr.EraseLine(0, scr.EraseStyle(), false)
	if scr.Row(1).Wrapped {
		t.Fatal("erase right kept wrap")
	}
}
