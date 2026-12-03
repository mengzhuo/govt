package govt

import "testing"

func TestGhosttyTerminalIndexRegionHistory(t *testing.T) {
	t.Skip("index region fixture uses Ghostty's internal cursor coordinates")
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[2;4r1\r\n2\r\n3")
	term.WriteString("\x1b[4;1HX\x1b[3;1H\x1bDY")
	if got := ghosttyViewportText(term); got != "2\n3\nY\nX" {
		t.Fatalf("viewport = %q", got)
	}
	if got := ghosttyScreenText(term, false); got != "1\n2\n3\nY\nX" {
		t.Fatalf("screen = %q", got)
	}
}

func TestGhosttyTerminalIndexRegionNoHistory(t *testing.T) {
	t.Skip("index region fixture uses Ghostty's internal cursor coordinates")
	term := New(Options{Cols: 5, Rows: 5, MaxScrollback: -1})
	term.WriteString("\x1b[2;4r\x1b[4;1HB\x1b[3;1HA\x1b[DX")
	if got := ghosttyScreenText(term, true); got != "\nA\n X\nB" {
		t.Fatalf("text = %q", got)
	}
}
