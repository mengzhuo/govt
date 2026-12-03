package govt

import "testing"

func TestGhosttyTerminalEraseCharsBeyond(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("ABCDE\x1b[1;1H\x1b[100X")
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseCharsBG(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[48:2::1:2:3mABCDE\x1b[1;1H\x1b[2X")
	if got := term.Cell(0, 0).Style.BG; got != RGBColor(1, 2, 3) {
		t.Fatalf("bg = %v", got)
	}
	if got := ghosttyScreenText(term, true); got != "  CDE" {
		t.Fatalf("text = %q", got)
	}
}
