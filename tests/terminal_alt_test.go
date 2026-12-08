package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalAltScreen47(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("1A\x1b[?47h")
	if !term.UsingAltScreen() {
		t.Fatal("not alt")
	}
	if got := screenText(term, true); got != "" {
		t.Fatalf("alt empty = %q", got)
	}
	term.WriteString("2B")
	if got := screenText(term, true); got != "  2B" {
		t.Fatalf("alt = %q", got)
	}
	term.WriteString("\x1b[?47l")
	if term.UsingAltScreen() {
		t.Fatal("still alt")
	}
	if got := screenText(term, true); got != "1A" {
		t.Fatalf("primary = %q", got)
	}
	term.WriteString("\x1b[?47h")
	if got := screenText(term, true); got != "  2B" {
		t.Fatalf("alt retained = %q", got)
	}
}
