package govt

import "testing"

func TestGhosttyScreenResizeMoreColsNoReflow(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1, DisableReflow: true})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.Resize(20, 3)
	if got := ghosttyViewportText(term); got != "1ABCD\n2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenResizeLessColsNoReflow(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1, DisableReflow: true})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.Resize(4, 3)
	if got := ghosttyViewportText(term); got != "1ABC\n2EFG\n3IJK" {
		t.Fatalf("text = %q", got)
	}
}
