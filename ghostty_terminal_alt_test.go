package govt

import "testing"

func TestGhosttyTerminalAltScreen47(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("1A\x1b[?47h")
	if !term.UsingAltScreen() {
		t.Fatal("not alt")
	}
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("alt empty = %q", got)
	}
	term.WriteString("2B")
	if got := ghosttyScreenText(term, true); got != "  2B" {
		t.Fatalf("alt = %q", got)
	}
	term.WriteString("\x1b[?47l")
	if term.UsingAltScreen() {
		t.Fatal("still alt")
	}
	if got := ghosttyScreenText(term, true); got != "1A" {
		t.Fatalf("primary = %q", got)
	}
	term.WriteString("\x1b[?47h")
	if got := ghosttyScreenText(term, true); got != "  2B" {
		t.Fatalf("alt retained = %q", got)
	}
}
