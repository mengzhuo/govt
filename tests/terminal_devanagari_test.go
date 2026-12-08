package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalDevanagariWide(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?2027hक्‍ष")
	if c := term.Cursor(); c.X != 2 {
		t.Fatalf("cursor = %+v cell0=%+v cell1=%+v", c, term.Cell(0, 0), term.Cell(1, 0))
	}
	c := term.Cell(0, 0)
	if c.Rune != 'क' || !c.Wide {
		t.Fatalf("cell = %+v", c)
	}
	if !term.Cell(1, 0).Cont {
		t.Fatalf("tail = %+v", term.Cell(1, 0))
	}
	for _, want := range []rune{0x094d, 0x200d, 0x0937} {
		found := false
		for _, r := range c.CombiningRunes() {
			if r == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing %U in %+v", want, c.CombiningRunes())
		}
	}
}

func TestTerminalDevanagariNextLine(t *testing.T) {
	term := New(Options{Cols: 3, Rows: 5})
	term.WriteString("\x1b[?2027h\x1b[1;3Hक्‍ष")
	if c := term.Cursor(); c.X != 2 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(2, 0); !c.Cont {
		t.Fatalf("spacer = %+v", c)
	}
	if c := term.Cell(0, 1); c.Rune != 'क' || !c.Wide {
		t.Fatalf("wide = %+v", c)
	}
}
