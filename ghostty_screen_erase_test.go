package govt

import "testing"

// Ghostty: "Screen eraseRows history"
func TestGhosttyScreenEraseHistory(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5, MaxScrollback: 1000})
	term.WriteString("1\r\n2\r\n3\r\n4\r\n5\r\n6")
	if got := ghosttyScreenText(term, true); got != "2\n3\n4\n5\n6" {
		t.Fatalf("active = %q", got)
	}
	if got := ghosttyScreenText(term, false); got != "1\n2\n3\n4\n5\n6" {
		t.Fatalf("all = %q", got)
	}
	term.WriteString("\x1b[3J")
	if got := ghosttyScreenText(term, false); got != "2\n3\n4\n5\n6" {
		t.Fatalf("erased = %q", got)
	}
}

// Ghostty: "Screen eraseRows history with more lines"
func TestGhosttyScreenEraseHistoryMore(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5, MaxScrollback: 1000})
	term.WriteString("A\r\nB\r\nC\r\n1\r\n2\r\n3\r\n4\r\n5\r\n6")
	if got := ghosttyScreenText(term, true); got != "2\n3\n4\n5\n6" {
		t.Fatalf("active = %q", got)
	}
	if got := ghosttyScreenText(term, false); got != "A\nB\nC\n1\n2\n3\n4\n5\n6" {
		t.Fatalf("all = %q", got)
	}
	term.WriteString("\x1b[3J")
	if got := ghosttyScreenText(term, false); got != "2\n3\n4\n5\n6" {
		t.Fatalf("erased = %q", got)
	}
}

// Ghostty: "Screen eraseRows active partial"
func TestGhosttyScreenEraseActivePartial(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5, MaxScrollback: -1})
	term.WriteString("1\r\n2\r\n3")
	if got := ghosttyScreenText(term, true); got != "1\n2\n3" {
		t.Fatalf("before = %q", got)
	}
	term.Screen().EraseActive(1)
	if got := ghosttyScreenText(term, true); got != "3" {
		t.Fatalf("after = %q", got)
	}
}
