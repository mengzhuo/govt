package govt

import "testing"

func TestGhosttyTerminalDeleteWideRightMargin(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 3})
	term.WriteString("123456橋")
	term.WriteString("\x1b[?69h\x1b[2;7s\x1b[1;2H\x1b[P")
	if got := ghosttyScreenText(term, true); got != "13456" {
		t.Fatalf("text = %q", got)
	}
}
