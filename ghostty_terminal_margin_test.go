package govt

import "testing"

func marginTerm() *Terminal {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABC\r\nDEF\r\nGHI")
	return term
}

func TestGhosttyTerminalMarginSimple(t *testing.T) {
	term := marginTerm()
	term.WriteString("\x1b[1;1r\x1b[T")
	if got := ghosttyScreenText(term, true); got != "\nABC\nDEF\nGHI" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalMarginTopOnly(t *testing.T) {
	term := marginTerm()
	term.WriteString("\x1b[2;0r\x1b[T")
	if got := ghosttyScreenText(term, true); got != "ABC\n\nDEF\nGHI" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalMarginTopBottom(t *testing.T) {
	term := marginTerm()
	term.WriteString("\x1b[1;2r\x1b[T")
	if got := ghosttyScreenText(term, true); got != "\nABC\nGHI" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalMarginEqual(t *testing.T) {
	term := marginTerm()
	term.WriteString("\x1b[3;3r\x1b[T")
	if got := ghosttyScreenText(term, true); got != "\nABC\nDEF\nGHI" {
		t.Fatalf("text = %q", got)
	}
}
