package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalDeleteWideTail(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 10})
	term.WriteString("A橋123\x1b[1;3H\x1b[P")
	if got := screenText(term, true); got != "A 123" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalDeleteWideHead(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 10})
	term.WriteString("橋123\x1b[1;1H\x1b[P")
	if c := term.Cell(0, 0); c.Rune != 0 || c.Wide || c.Cont {
		t.Fatalf("cell0 = %+v", c)
	}
	if c := term.Cell(1, 0); c.Rune != '1' || c.Wide {
		t.Fatalf("cell1 = %+v", c)
	}
}

func TestTerminalDeleteWideEnd(t *testing.T) {
	term := New(Options{Cols: 6, Rows: 10})
	term.WriteString("A橋123\x1b[1;1H\x1b[P")
	if c := term.Cell(0, 0); c.Rune != '橋' || !c.Wide {
		t.Fatalf("cell0 = %+v", c)
	}
	if c := term.Cell(1, 0); !c.Cont {
		t.Fatalf("cell1 = %+v", c)
	}
}

func TestTerminalDeleteWideSpacerHead(t *testing.T) {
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

func TestTerminalDeleteWideTailSplit(t *testing.T) {
	term := New(Options{Cols: 8, Rows: 3})
	term.WriteString(".......😀abcde😀......")
	if got := screenText(term, true); got != ".......\n😀abcde\n😀......" {
		t.Fatalf("before = %q", got)
	}
	term.WriteString("\x1b[2;2H")
	term.ClearDirty()
	term.WriteString("\x1b[3P")
	if got := screenText(term, true); got != ".......\n cde\n😀......" {
		t.Fatalf("after = %q", got)
	}
	if !term.IsDirty(0) || !term.IsDirty(1) || term.IsDirty(2) {
		t.Fatalf("dirty = %v %v %v", term.IsDirty(0), term.IsDirty(1), term.IsDirty(2))
	}
}
