package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalEraseSpacerDirty(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCD字")
	if c := term.Cell(4, 0); !c.Cont {
		t.Fatalf("spacer = %+v", c)
	}
	term.WriteString("\x1b[2;1H")
	term.ClearDirty()
	term.WriteString("\x1b[X")
	if !term.IsDirty(0) || !term.IsDirty(1) {
		t.Fatalf("dirty = %v %v", term.IsDirty(0), term.IsDirty(1))
	}
	if term.IsDirty(2) {
		t.Fatal("row2 dirty")
	}
	if c := term.Cell(4, 0); c.Cont || c.Wide {
		t.Fatalf("cell = %+v", c)
	}
}
