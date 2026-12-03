package govt

import "testing"

func TestGhosttyTerminalInsertBlanks(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 2})
	term.WriteString("ABC\x1b[1;1H\x1b[2@")
	if got := ghosttyScreenText(term, true); got != "  ABC" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertBlanksPush(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 2})
	term.WriteString("ABC\x1b[1;1H\x1b[2@")
	if got := ghosttyScreenText(term, true); got != "  A" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertBlanksOverflow(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 2})
	term.WriteString("ABC\x1b[1;1H\x1b[5@")
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertBlanksBackground(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("ABC\x1b[1;1H\x1b[48:2::255:0:0m\x1b[2@")
	if got := ghosttyScreenText(term, true); got != "  ABC" {
		t.Fatalf("text = %q", got)
	}
	for x := 0; x < 2; x++ {
		if got := term.Cell(x, 0).Style.BG; got != RGBColor(255, 0, 0) {
			t.Fatalf("cell %d bg = %v", x, got)
		}
	}
}

func TestGhosttyTerminalInsertBlanksShiftOff(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 10})
	term.WriteString("  ABC\x1b[1;3H\x1b[2@X")
	if got := ghosttyScreenText(term, true); got != "  X A" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalInsertBlanksWide(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 10})
	term.WriteString("123橋\x1b[1;1H\x1b[1@")
	if got := ghosttyScreenText(term, true); got != " 123" {
		t.Fatalf("text = %q", got)
	}
}
