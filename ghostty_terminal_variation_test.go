package govt

import "testing"

func TestGhosttyTerminalVariationZWJ(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027h🏴\u200D☠\uFE0F")
	c := term.Cell(0, 0)
	if c.Rune != '🏴' || !c.Wide {
		t.Fatalf("cell = %+v", c)
	}
	found := false
	for _, r := range c.Combining {
		if r == 0xFE0F {
			found = true
		}
	}
	if !found {
		t.Fatalf("VS16 not applied: %+v", c.Combining)
	}
}

func TestGhosttyTerminalGraphemeMode2027(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027h👨‍👩‍👧")
	if c := term.Cursor(); c.X != 2 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(0, 0); c.Rune != '👨' || !c.Wide || len(c.Combining) == 0 {
		t.Fatalf("cell = %+v", c)
	}
}
