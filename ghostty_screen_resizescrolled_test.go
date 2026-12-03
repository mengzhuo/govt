package govt

import "testing"

func TestGhosttyScreenResizeScrolled(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToRow(0)
	term.Resize(6, 3)
	if got := ghosttyViewportText(term); got != "1\n2\n3" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenResizeScrolledOutput(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToRow(0)
	term.Resize(6, 3)
	term.WriteString("X")
	if got := ghosttyViewportText(term); got != "1\n2\n3" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenResizeScrolledClear(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToRow(0)
	term.Resize(6, 3)
	term.ClearHistory()
	if got := ghosttyViewportText(term); got != "3\n4\n5" {
		t.Fatalf("text = %q", got)
	}
}
