package govt

import "testing"

func TestGhosttyTerminalAltScreen1047(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("1A\x1b[?1047h")
	if !term.UsingAltScreen() {
		t.Fatal("not alt")
	}
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("alt = %q", got)
	}
	term.WriteString("2B")
	if got := ghosttyScreenText(term, true); got != "  2B" {
		t.Fatalf("alt text = %q", got)
	}
	term.WriteString("\x1b[?1047l")
	if got := ghosttyScreenText(term, true); got != "1A" {
		t.Fatalf("primary = %q", got)
	}
	term.WriteString("\x1b[?1047h")
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("alt again = %q", got)
	}
}

func TestGhosttyTerminalAltScreen1049(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("1A\x1b[?1049h")
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("alt = %q", got)
	}
	term.WriteString("2B")
	if got := ghosttyScreenText(term, true); got != "  2B" {
		t.Fatalf("alt text = %q", got)
	}
	term.WriteString("\x1b[?1049l")
	if got := ghosttyScreenText(term, true); got != "1A" {
		t.Fatalf("primary = %q", got)
	}
	term.WriteString("C")
	if got := ghosttyScreenText(term, true); got != "1AC" {
		t.Fatalf("cursor restore = %q", got)
	}
	term.WriteString("\x1b[?1049h")
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("alt again = %q", got)
	}
}
