package govt

import "testing"

func TestGhosttyScreenClearHistoryStress(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	for i := 0; i < 1000; i++ {
		term.WriteString("1\r\n2\r\n3\r\n")
	}
	term.ScrollToRow(0)
	term.ClearHistory()
	if got := ghosttyViewportText(term); got != "2\n3" {
		t.Fatalf("text = %q", got)
	}
}
