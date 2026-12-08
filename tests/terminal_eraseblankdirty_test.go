package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalEraseBlankDirty(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[2J\x1b[2;3H")
	term.Screen().SetCursorPendingWrap(true)
	term.ClearDirty()
	term.WriteString("\x1b[K")
	if !term.IsDirty(1) {
		t.Fatal("blank row not dirty")
	}
	if term.IsDirty(0) || term.IsDirty(2) {
		t.Fatal("unexpected dirty row")
	}
	if term.Cursor().PendingWrap {
		t.Fatal("pending remains")
	}
}
