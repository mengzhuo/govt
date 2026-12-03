package govt

import "testing"

// Ghostty: "Screen: resize (no reflow) more rows"
func TestGhosttyScreenResizeMoreRows(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1, DisableReflow: true})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.Resize(10, 10)
	if got := ghosttyViewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
}

// Ghostty: "Screen: resize (no reflow) less rows"
func TestGhosttyScreenResizeLessRows(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1, DisableReflow: true})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.Resize(10, 2)
	if c := term.Cursor(); c.X != 5 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := ghosttyViewportText(term); got != "2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
}

// Ghostty: "Screen: resize (no reflow) more cols"
func TestGhosttyScreenResizeMoreCols(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1, DisableReflow: true})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.Resize(20, 3)
	if got := ghosttyViewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
}

// Ghostty: "Screen: resize (no reflow) less cols"
func TestGhosttyScreenResizeLessCols(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1, DisableReflow: true})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.Resize(4, 3)
	if got := ghosttyViewportText(term); got != "1ABC\n2EFG\n3IJK" {
		t.Fatalf("text = %q", got)
	}
}

// Ghostty: "Screen: resize (no reflow) more rows with scrollback cursor end"
func TestGhosttyScreenResizeMoreRowsScrollback(t *testing.T) {
	term := New(Options{Cols: 7, Rows: 3, MaxScrollback: 2, DisableReflow: true})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4ABCD\r\n5EFGH")
	term.Resize(7, 10)
	if got := ghosttyViewportText(term); got != "1ABCD\n2EFGH\n3IJKL\n4ABCD\n5EFGH" {
		t.Fatalf("text = %q", got)
	}
}
