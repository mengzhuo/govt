package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalVariationZWJ(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027h🏴\u200D☠\uFE0F")
	c := term.Cell(0, 0)
	if c.Rune != '🏴' || !c.Wide {
		t.Fatalf("cell = %+v", c)
	}
	found := false
	for _, r := range c.CombiningRunes() {
		if r == 0xFE0F {
			found = true
		}
	}
	if !found {
		t.Fatalf("VS16 not applied: %+v", c.CombiningRunes())
	}
}

func TestTerminalGraphemeMode2027(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\x1b[?2027h👨‍👩‍👧")
	if c := term.Cursor(); c.X != 2 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(0, 0); c.Rune != '👨' || !c.Wide || c.CombiningLen() == 0 {
		t.Fatalf("cell = %+v", c)
	}
}
