package govt

import "testing"

func TestGhosttyTerminalIndexBottomPrimary(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[5;1HA\x1bDX")
	if got := ghosttyScreenText(term, true); got != "\n\n\nA\n X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalIndexBottomBackground(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[5;1HA\x1b[48:2::255:0:0m\x1bD")
	for x := 0; x < 5; x++ {
		if got := term.Cell(x, 4).Style.BG; got != RGBColor(255, 0, 0) {
			t.Fatalf("cell %d bg = %v", x, got)
		}
	}
}
