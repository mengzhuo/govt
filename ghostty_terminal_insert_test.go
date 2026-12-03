package govt

import "testing"

func TestGhosttyTerminalInsertLinesSimple(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI")
	term.WriteString("\x1b[2;2H\x1b[L")
	if got := ghosttyScreenText(term, true); got != "ABC\n\nDEF\nGHI" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertLinesBackground(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI")
	term.WriteString("\x1b[2;2H\x1b[48:2::255:0:0m\x1b[L")
	for x := 0; x < 5; x++ {
		if got := term.Cell(x, 1).Style.BG; got != RGBColor(255, 0, 0) {
			t.Fatalf("cell %d bg = %v", x, got)
		}
	}
}

func TestGhosttyTerminalInsertLinesZero(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("\x1b[1;1H\x1b[0L")
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertLinesMoreThanRemaining(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("A\r\nB\r\nC\r\nD\r\nE")
	term.WriteString("\x1b[2;1H\x1b[20L")
	if got := ghosttyScreenText(term, true); got != "A" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertLinesPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE")
	if !term.Cursor().PendingWrap {
		t.Fatal("pending")
	}
	term.WriteString("\x1b[L")
	if term.Cursor().PendingWrap {
		t.Fatal("insert did not clear pending")
	}
	term.WriteString("B")
	if got := ghosttyScreenText(term, true); got != "B\nABCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertBlanksPushOff(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 2})
	term.WriteString("ABC\x1b[1;1H\x1b[2@")
	if got := ghosttyScreenText(term, true); got != "  A" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertBlanksMoreThanSize(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 2})
	term.WriteString("ABC\x1b[1;1H\x1b[5@")
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertBlanksFits(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC\x1b[1;1H\x1b[2@")
	if got := ghosttyScreenText(term, true); got != "  ABC" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertBlanksBG(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC\x1b[1;1H\x1b[48:2::255:0:0m\x1b[2@")
	if got := ghosttyScreenText(term, true); got != "  ABC" {
		t.Fatalf("text = %q", got)
	}
	if got := term.Cell(0, 0).Style.BG; got != RGBColor(255, 0, 0) {
		t.Fatalf("bg = %v", got)
	}
}
