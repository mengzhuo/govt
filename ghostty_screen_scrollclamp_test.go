package govt

import "testing"

func TestGhosttyScreenScrollToRowClamp(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToRow(-100)
	if got := ghosttyViewportText(term); got != "1\n2\n3" {
		t.Fatalf("top = %q", got)
	}
	term.ScrollToRow(100)
	if got := ghosttyViewportText(term); got != "3\n4\n5" {
		t.Fatalf("bottom = %q", got)
	}
}

func TestGhosttyScreenScrollToBottom(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToRow(0)
	term.ScrollToBottom()
	if got := ghosttyViewportText(term); got != "3\n4\n5" {
		t.Fatalf("bottom = %q", got)
	}
}

func TestGhosttyScreenScrollBottomAgain(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToBottom()
	term.ScrollToBottom()
	if got := ghosttyViewportText(term); got != "3\n4\n5" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenScrollBottomNoHistory(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3")
	term.ScrollToBottom()
	if got := ghosttyViewportText(term); got != "1\n2\n3" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenScrollToRowExact(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: 10})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5")
	term.ScrollToRow(1)
	if got := ghosttyViewportText(term); got != "2\n3\n4" {
		t.Fatalf("text = %q", got)
	}
}
