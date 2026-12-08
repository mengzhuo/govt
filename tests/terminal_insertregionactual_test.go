package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInsertLinesRegionColumns(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC123\r\nDEF456\r\nGHI789")
	term.WriteString("\x1b[?69h\x1b[2;4s\x1b[2;3H")
	term.ClearDirty()
	term.WriteString("\x1b[L")
	if got := screenText(term, true); got != "ABC123\nD   56\nGEF489\n HI7" {
		t.Fatalf("text = %q", got)
	}
	if term.IsDirty(0) {
		t.Fatal("row0 dirty")
	}
	for y := 1; y <= 3; y++ {
		if !term.IsDirty(y) {
			t.Fatalf("row %d clean", y)
		}
	}
}
