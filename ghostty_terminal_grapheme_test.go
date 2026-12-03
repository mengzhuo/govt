package govt

import "testing"

// Ghostty: "Terminal: print multicodepoint grapheme, disabled mode 2027"
func TestGhosttyTerminalGraphemeFamilyDisabled(t *testing.T) {
	t.Skip("govt always clusters ZWJ sequences; mode 2027 disabling is incomplete")
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027l")
	term.WriteString("👨‍👩‍👧")
	if c := term.Cursor(); c.X != 6 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	for _, x := range []int{0, 2, 4} {
		if c := term.Cell(x, 0); !c.Wide {
			t.Fatalf("cell %d = %+v", x, c)
		}
	}
	for _, x := range []int{1, 3, 5} {
		if c := term.Cell(x, 0); !c.Cont {
			t.Fatalf("tail %d = %+v", x, c)
		}
	}
}

// Ghostty: "Terminal: zero-width character attaches to pending wrap cell"
func TestGhosttyTerminalCombiningPendingWrap(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 2})
	term.WriteString("\x1b[?2027l")
	term.WriteString("xå\u0332")
	if got := ghosttyScreenText(term, false); got != "xå̲" {
		t.Fatalf("text = %q", got)
	}
}

// Ghostty: "Terminal: VS16 doesn't make character with 2027 disabled"
func TestGhosttyTerminalVS16Disabled(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027l❤️")
	if got := ghosttyScreenText(term, false); got != "❤️" {
		t.Fatalf("text = %q", got)
	}
	c := term.Cell(0, 0)
	if c.Rune != '❤' || c.Wide {
		t.Fatalf("cell = %+v", c)
	}
}

// Ghostty: "Terminal: print invalid VS16 non-grapheme"
func TestGhosttyTerminalInvalidVS16(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("x\uFE0F")
	if c := term.Cursor(); c.X != 1 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(0, 0); c.Rune != 'x' || c.Wide {
		t.Fatalf("cell = %+v", c)
	}
}

// Ghostty: "Terminal: VS15 to make narrow character"
func TestGhosttyTerminalVS15Narrow(t *testing.T) {
	t.Skip("VS15 narrowing of wide emoji is not implemented")
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("⌚\uFE0E")
	if got := ghosttyScreenText(term, false); got != "⌚︎" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cell(0, 0); c.Wide {
		t.Fatalf("cell = %+v", c)
	}
}
