package govt

import "testing"

func TestGhosttyTerminalReverseWrapPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?7h\x1b[?45hABCDE\x1b[DX")
	if got := ghosttyScreenText(term, true); got != "ABCDX" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalReverseWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?7h\x1b[?45hABCDE1\x1b[2DX")
	if got := ghosttyScreenText(term, true); got != "ABCDX\n1" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalReverseWrapNoSoft(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?7h\x1b[?45hABCDE\r\n1\x1b[2DX")
	if got := ghosttyScreenText(term, true); got != "ABCDE\nX" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalReverseWrapExtended(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?7h\x1b[?1045hABCDE\r\n1\x1b[2DX")
	if got := ghosttyScreenText(term, true); got != "ABCDX\n1" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalReverseWrapBottom(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[?7h\x1b[?1045hABCDE\r\n1\x1b[7DX")
	if got := ghosttyScreenText(term, true); got != "ABCDE\n1\n    X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalReverseWrapPriority(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[?7h\x1b[?45h\x1b[?1045hABCDE\r\n1\x1b[7DX")
	if got := ghosttyScreenText(term, true); got != "ABCDE\n1\n    X" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalReverseWrapTopMargin(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?7h\x1b[?45h\x1b[3;5r\x1b[1;2H\x1b[1000D")
	if c := term.Cursor(); c.X != 0 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestGhosttyTerminalReverseWrapExtendedAboveTop(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?7h\x1b[?1045h\x1b[3;5r\x1b[2;1H\x1b[1000D")
	if c := term.Cursor(); c.X != 0 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
}
