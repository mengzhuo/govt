package govt

import "testing"

func TestGhosttyTerminalInsertDeleteSoftWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDEFGH")
	term.WriteString("\x1b[1;1H\x1b[L")
	if !term.Screen().lines[1].Wrapped {
		t.Fatalf("after insert wrap=%v", term.Screen().lines[1].Wrapped)
	}
	term.WriteString("\x1b[M")
	if !term.Screen().lines[0].Wrapped {
		t.Fatalf("after delete wrap=%v", term.Screen().lines[0].Wrapped)
	}
}

func TestGhosttyTerminalInsertLinesLink(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b]8;;https://a\x1b\\ABCDE\x1b]8;;\x1b\\\r\nFGHIJ\r\nKLMNO")
	term.WriteString("\x1b[1;1H\x1b[L")
	if got := term.Cell(0, 1).Link; got == 0 {
		t.Fatal("link lost on shift")
	}
	if got := term.Cell(0, 0).Link; got != 0 {
		t.Fatal("blank row has link")
	}
}

func TestGhosttyTerminalDeleteLinesLink(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\r\n\x1b]8;;https://a\x1b\\FGHIJ\x1b]8;;\x1b\\\r\nKLMNO")
	term.WriteString("\x1b[1;1H\x1b[M")
	if got := term.Cell(0, 0).Link; got == 0 {
		t.Fatal("link lost on shift")
	}
	if got := term.Cell(0, 1).Link; got != 0 {
		t.Fatal("blank row has link")
	}
}

func TestGhosttyTerminalScrollClearLink(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("\x1b]8;;https://a\x1b\\ABCDE\x1b]8;;\x1b\\")
	term.Screen().ScrollClear()
	if got := term.HistoryCell(0, 0).Link; got == 0 {
		t.Fatal("history link missing")
	}
}
