package govt

import "testing"

// Ghostty: "Terminal: print charset"
func TestGhosttyTerminalCharset(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b)0\x1b*0\x1b+0") // G1/G2/G3 should not affect GL
	term.WriteString("\x60")
	term.WriteString("\x60")
	term.WriteString("\x1b(B\x60")
	term.WriteString("\x1b(0\x60")
	if got := ghosttyScreenText(term, false); got != "\x60\x60\x60◆" {
		t.Fatalf("charset = %q", got)
	}
}

// Ghostty: "Terminal: print charset outside of ASCII"
func TestGhosttyTerminalCharsetOutsideASCII(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b)0\x1b*0\x1b+0")
	term.WriteString("\x1b(0\x60")
	term.WriteString("😀")
	if got := ghosttyScreenText(term, false); got != "◆😀" {
		t.Fatalf("outside = %q", got)
	}
}

// Ghostty: "Terminal: print wide codepoint in a charset prints it unmapped"
func TestGhosttyTerminalCharsetWide(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 2})
	term.WriteString("\x1b(0\x60😀a")
	if c := term.Cursor(); c.X != 4 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(1, 0); c.Rune != '😀' || !c.Wide {
		t.Fatalf("wide cell = %+v", c)
	}
	if got := ghosttyScreenText(term, false); got != "◆😀▒" {
		t.Fatalf("text = %q", got)
	}
}
