package govt

import "testing"

func TestGhosttyScreenScrollAbove(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.WriteString("\x1b[2;1H")
	term.Screen().CursorScrollAbove()
	if got := ghosttyViewportText(term); got != "2EFGH\n\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
	if got := ghosttyScreenText(term, false); got != "1ABCD\n2EFGH\n\n3IJKL" {
		t.Fatalf("screen = %q", got)
	}
}

func TestGhosttyScreenScrollAboveBottom(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.Screen().CursorScrollAbove()
	if got := ghosttyViewportText(term); got != "2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenScrollAboveNoHistoryBottom(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.Screen().CursorScrollAbove()
	if got := ghosttyViewportText(term); got != "2EFGH\n3IJKL" {
		t.Fatalf("bottom = %q", got)
	}
}

func TestGhosttyScreenScrollAboveNoHistoryMiddle(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.WriteString("\x1b[2;1H")
	term.Screen().CursorScrollAbove()
	if got := ghosttyViewportText(term); got != "2EFGH\n\n3IJKL" {
		t.Fatalf("middle = %q", got)
	}
}

func TestGhosttyScreenScrollAboveTop(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	term.WriteString("\x1b[48:2::155:0:0m1ABCD\r\n2EFGH\r\n3IJKL")
	term.WriteString("\x1b[1;1H")
	term.Screen().CursorScrollAbove()
	if got := ghosttyViewportText(term); got != "2EFGH\n\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
	if got := term.Cell(0, 1).Style.BG; got != RGBColor(155, 0, 0) {
		t.Fatalf("bg = %v", got)
	}
}
