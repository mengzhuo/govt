package govt

import "testing"

func TestGhosttyTerminalDeleteLinesRegionColumns(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC123\r\nDEF456\r\nGHI789")
	term.WriteString("\x1b[?69h\x1b[2;4s\x1b[2;3H")
	term.ClearDirty()
	term.WriteString("\x1b[M")
	if got := ghosttyScreenText(term, true); got != "ABC123\nDHI756\nG   89" {
		t.Fatalf("text = %q", got)
	}
	if term.IsDirty(0) {
		t.Fatal("row0 dirty")
	}
	for y := 1; y <= 2; y++ {
		if !term.IsDirty(y) {
			t.Fatalf("row %d clean", y)
		}
	}
}

func TestGhosttyTerminalDeleteLinesRegionTop(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC123\r\nDEF456\r\nGHI789")
	term.WriteString("\x1b[?69h\x1b[2;4s\x1b[1;3H")
	term.ClearDirty()
	term.WriteString("\x1b[M")
	if got := ghosttyScreenText(term, true); got != "AEF423\nDHI756\nG   89" {
		t.Fatalf("text = %q", got)
	}
	for y := 0; y <= 2; y++ {
		if !term.IsDirty(y) {
			t.Fatalf("row %d clean", y)
		}
	}
}

func TestGhosttyTerminalDeleteLinesRegionHighCount(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC123\r\nDEF456\r\nGHI789")
	term.WriteString("\x1b[?69h\x1b[2;4s\x1b[2;3H")
	term.ClearDirty()
	term.WriteString("\x1b[100M")
	if got := ghosttyScreenText(term, true); got != "ABC123\nD   56\nG   89" {
		t.Fatalf("text = %q", got)
	}
	if term.IsDirty(0) {
		t.Fatal("row0 dirty")
	}
	for y := 1; y <= 2; y++ {
		if !term.IsDirty(y) {
			t.Fatalf("row %d clean", y)
		}
	}
}
