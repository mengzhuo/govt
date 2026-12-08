package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalEraseBelowSkipsBlank(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[2JABC\x1b[1;1H")
	scr := term.Screen()
	scr.Row(1).Wrapped = true
	term.ClearDirty()
	term.WriteString("\x1b[J")
	if !term.IsDirty(0) {
		t.Fatal("content row not dirty")
	}
	if term.IsDirty(1) {
		t.Fatal("blank row dirty")
	}
	if scr.Row(1).Wrapped {
		t.Fatal("blank row wrap not reset")
	}
	if !scr.Row(1).Blank {
		t.Fatal("row not blank")
	}
}

func TestTerminalEraseAboveSkipsBlank(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[2J\x1b[2;1HABC\x1b[2;2H")
	scr := term.Screen()
	scr.Row(0).Wrapped = true
	term.ClearDirty()
	term.WriteString("\x1b[1J")
	if !term.IsDirty(1) {
		t.Fatal("content row not dirty")
	}
	if term.IsDirty(0) {
		t.Fatal("blank row dirty")
	}
	if scr.Row(0).Wrapped {
		t.Fatal("blank row wrap not reset")
	}
}
