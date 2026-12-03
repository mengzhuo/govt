package govt

import "testing"

func TestGhosttyScreenScrollAlt(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.WriteString("\x1b[?1049h\x1b[HA")
	term.ScrollToRow(1)
	if got := ghosttyViewportText(term); got != "A" {
		t.Fatalf("alt = %q", got)
	}
}

func TestGhosttyScreenScrollNoHistoryRows(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToRow(1)
	if got := ghosttyViewportText(term); got != "3\n4\n5" {
		t.Fatalf("text = %q", got)
	}
}
