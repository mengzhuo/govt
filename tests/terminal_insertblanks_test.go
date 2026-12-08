package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalInsertBlanks(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("ABC\x1b[1;1H\x1b[2@")
	if got := screenText(term, true); got != "  ABC" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertBlanksPush(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 2})
	term.WriteString("ABC\x1b[1;1H\x1b[2@")
	if got := screenText(term, true); got != "  A" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertBlanksOverflow(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 2})
	term.WriteString("ABC\x1b[1;1H\x1b[5@")
	if got := screenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertBlanksBackground(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC\x1b[1;1H\x1b[48:2::255:0:0m\x1b[2@")
	if got := screenText(term, true); got != "  ABC" {
		t.Fatalf("text = %q", got)
	}
	for x := 0; x < 2; x++ {
		if got := term.Cell(x, 0).Style.BG; got != RGBColor(255, 0, 0) {
			t.Fatalf("cell %d bg = %v", x, got)
		}
	}
}

func TestTerminalInsertBlanksShiftOff(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 10})
	term.WriteString("  ABC\x1b[1;3H\x1b[2@X")
	if got := screenText(term, true); got != "  X A" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalInsertBlanksWide(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 10})
	term.WriteString("123橋\x1b[1;1H\x1b[1@")
	if got := screenText(term, true); got != " 123" {
		t.Fatalf("text = %q", got)
	}
}
