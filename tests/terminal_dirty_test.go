package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalDirtyWrite(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("A")
	if !term.IsDirty(0) {
		t.Fatal("written row not dirty")
	}
	if term.IsDirty(1) {
		t.Fatal("untouched row dirty")
	}
}

func TestTerminalDirtyClearErase(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE")
	term.ClearDirty()
	if term.IsDirty(0) {
		t.Fatal("clear failed")
	}
	term.WriteString("\x1b[K")
	if !term.IsDirty(0) {
		t.Fatal("erase not dirty")
	}
}

func TestTerminalDirtyCursor(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("A\x1b[3;1H")
	if !term.IsDirty(0) || !term.IsDirty(2) {
		t.Fatal("cursor move rows not dirty")
	}
}
