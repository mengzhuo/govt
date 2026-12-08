package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInsertLinesSimple(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI")
	term.WriteString("\x1b[2;2H\x1b[L")
	if got := screenText(term, true); got != "ABC\n\nDEF\nGHI" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertLinesBackground(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI")
	term.WriteString("\x1b[2;2H\x1b[48:2::255:0:0m\x1b[L")
	for x := 0; x < 5; x++ {
		if got := term.Cell(x, 1).Style.BG; got != RGBColor(255, 0, 0) {
			t.Fatalf("cell %d bg = %v", x, got)
		}
	}
}

func TestTerminalInsertLinesZero(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("\x1b[1;1H\x1b[0L")
	if got := screenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertLinesMoreThanRemaining(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 5})
	term.WriteString("A\r\nB\r\nC\r\nD\r\nE")
	term.WriteString("\x1b[2;1H\x1b[20L")
	if got := screenText(term, true); got != "A" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertLinesPending(t *testing.T) {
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
	if got := screenText(term, true); got != "B\nABCDE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertBlanksPushOff(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 2})
	term.WriteString("ABC\x1b[1;1H\x1b[2@")
	if got := screenText(term, true); got != "  A" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertBlanksMoreThanSize(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 2})
	term.WriteString("ABC\x1b[1;1H\x1b[5@")
	if got := screenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertBlanksFits(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC\x1b[1;1H\x1b[2@")
	if got := screenText(term, true); got != "  ABC" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertBlanksBG(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC\x1b[1;1H\x1b[48:2::255:0:0m\x1b[2@")
	if got := screenText(term, true); got != "  ABC" {
		t.Fatalf("text = %q", got)
	}
	if got := term.Cell(0, 0).Style.BG; got != RGBColor(255, 0, 0) {
		t.Fatalf("bg = %v", got)
	}
}
