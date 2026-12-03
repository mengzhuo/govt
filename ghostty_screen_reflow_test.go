package govt

import "testing"

// Ghostty: "Screen: resize more cols with reflow that fits full width"
func TestGhosttyScreenReflowFitsFullWidth(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD2EFGH\r\n3IJKL")
	if got := ghosttyViewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("initial = %q", got)
	}
	term.WriteString("\x1b[2;1H")
	term.Resize(10, 3)
	if got := ghosttyViewportText(term); got != "1ABCD2EFGH\n3IJKL" {
		t.Fatalf("reflow = %q", got)
	}
	if c := term.Cursor(); c.X != 5 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}

// Ghostty: "Screen: resize more cols with reflow that ends in newline"
func TestGhosttyScreenReflowEndsNewline(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD2EFGH\r\n3IJKL")
	if got := ghosttyViewportText(term); got != "1ABCD2\nEFGH\n3IJKL" {
		t.Fatalf("initial = %q", got)
	}
	term.Resize(10, 3)
	if got := ghosttyViewportText(term); got != "1ABCD2EFGH\n3IJKL" {
		t.Fatalf("reflow = %q", got)
	}
}

// Ghostty: "Screen: resize more cols with reflow that forces more wrapping"
func TestGhosttyScreenReflowForcesWrapping(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD2EFGH\r\n3IJKL")
	term.Resize(7, 3)
	if got := ghosttyViewportText(term); got != "1ABCD2E\nFGH\n3IJKL" {
		t.Fatalf("reflow = %q", got)
	}
}
