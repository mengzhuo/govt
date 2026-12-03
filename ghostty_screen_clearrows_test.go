package govt

import "testing"

func TestGhosttyScreenClearRows(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().ClearRows(0, 1)
	if got := ghosttyScreenText(term, true); got != "\n\n3" {
		t.Fatalf("text = %q", got)
	}
	if !term.Screen().lines[0].Blank || !term.Screen().lines[1].Blank {
		t.Fatal("rows not blank")
	}
}

func TestGhosttyScreenClearRowsClamp(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("1\r\n2\r\n3")
	term.Screen().ClearRows(-5, 100)
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}
