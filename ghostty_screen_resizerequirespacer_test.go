package govt

import "testing"

func TestGhosttyScreenResizeRequireSpacer(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 2})
	term.WriteString("xx😀")
	if got := ghosttyViewportText(term); got != "xx\n😀" {
		t.Fatalf("initial = %q", got)
	}
	term.Resize(3, 2)
	if got := ghosttyViewportText(term); got != "xx\n😀" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cell(2, 0); !c.Cont {
		t.Fatalf("spacer = %+v", c)
	}
	if c := term.Cell(0, 1); c.Rune != '😀' || !c.Wide {
		t.Fatalf("wide = %+v", c)
	}
}
