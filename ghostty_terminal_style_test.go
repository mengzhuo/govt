package govt

import "testing"

func TestGhosttyTerminalDefaultStyle(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("A")
	if c := term.Cell(0, 0); c.Rune != 'A' || !c.Style.IsDefault() {
		t.Fatalf("cell = %+v", c)
	}
}

func TestGhosttyTerminalBoldStyle(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1mA")
	if c := term.Cell(0, 0); c.Rune != 'A' || !c.Style.Has(AttrBold) {
		t.Fatalf("cell = %+v", c)
	}
}

func TestGhosttyTerminalOverwriteStyle(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1mA\x1b[1;1H\x1b[0mB")
	if c := term.Cell(0, 0); c.Rune != 'B' || !c.Style.IsDefault() {
		t.Fatalf("cell = %+v", c)
	}
}

func TestGhosttyTerminalOldStylesInUse(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1mA\x1b[0mB")
	if c := term.Cell(0, 0); c.Rune != 'A' || !c.Style.Has(AttrBold) {
		t.Fatalf("A = %+v", c)
	}
	if c := term.Cell(1, 0); c.Rune != 'B' || !c.Style.IsDefault() {
		t.Fatalf("B = %+v", c)
	}
}
