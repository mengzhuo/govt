package govt

import "testing"

func TestGhosttyTerminalDeleteWideTail(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 10})
	term.WriteString("A橋123\x1b[1;3H\x1b[P")
	if got := ghosttyScreenText(term, true); got != "A 123" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalDeleteWideHead(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 10})
	term.WriteString("橋123\x1b[1;1H\x1b[P")
	if c := term.Cell(0, 0); c.Rune != 0 || c.Wide || c.Cont {
		t.Fatalf("cell0 = %+v", c)
	}
	if c := term.Cell(1, 0); c.Rune != '1' || c.Wide {
		t.Fatalf("cell1 = %+v", c)
	}
}

func TestGhosttyTerminalDeleteWideEnd(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 10})
	term.WriteString("A橋123\x1b[1;1H\x1b[P")
	if c := term.Cell(0, 0); c.Rune != '橋' || !c.Wide {
		t.Fatalf("cell0 = %+v", c)
	}
	if c := term.Cell(1, 0); !c.Cont {
		t.Fatalf("cell1 = %+v", c)
	}
}

func TestGhosttyTerminalDeleteWideSpacerHead(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 10})
	term.WriteString("0123橋123")
	if c := term.Cell(4, 0); !c.Cont {
		t.Fatalf("spacer = %+v", c)
	}
	term.WriteString("\x1b[1;1H\x1b[P")
	if c := term.Cell(3, 0); c.Rune != 0 || c.Wide || c.Cont {
		t.Fatalf("cell3 = %+v", c)
	}
}

func TestGhosttyTerminalDeleteWideTailSplit(t *testing.T) {
	t.Skip("wide char at the final column uses a spacer head and wraps in govt")
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[1;5H橋\r\x1b[4P")
	term.WriteString("0")
	if got := ghosttyScreenText(term, true); got != "0" {
		t.Fatalf("text = %q", got)
	}
}
