package govt

import "testing"

func TestGhosttyScreenClearActiveScrolled(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4MNOP")
	term.ScrollToRow(0)
	term.Screen().ClearRows(0, 2)
	if got := ghosttyViewportText(term); got != "1ABCD" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenClearActiveScrolledBottom(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4MNOP")
	term.ScrollToRow(0)
	term.Screen().ClearRows(0, 2)
	term.ScrollToBottom()
	if got := ghosttyViewportText(term); got != "" {
		t.Fatalf("text = %q", got)
	}
}
