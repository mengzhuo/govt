package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalEraseBlankUndirty(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABC")
	term.WriteString("\x1b[2J")
	term.ClearDirty()
	term.WriteString("\x1b[2J")
	if term.IsDirty(0) {
		t.Fatal("blank row marked dirty")
	}
}
