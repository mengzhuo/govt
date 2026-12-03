package govt

import "testing"

func TestGhosttyTerminalBlankBit(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	if !term.Screen().lines[0].Blank {
		t.Fatal("new row not blank")
	}
	term.WriteString("A")
	if term.Screen().lines[0].Blank {
		t.Fatal("written row blank")
	}
	term.WriteString("\x1b[2J")
	if !term.Screen().lines[0].Blank {
		t.Fatal("erased row not blank")
	}
}

func TestGhosttyTerminalBlankWideEdge(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[1;5H漢")
	if term.Screen().lines[0].Blank {
		t.Fatal("spacer head row blank")
	}
}

func TestGhosttyTerminalBlankEraseLine(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[2J\x1b[1;3H\x1b[K")
	if !term.Screen().lines[0].Blank {
		t.Fatal("erase line changed blank")
	}
}

func TestGhosttyTerminalBlankBackgroundOnly(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3})
	term.WriteString("\x1b[41m\x1b[K")
	if term.Screen().lines[0].Blank {
		t.Fatal("background-only row reported blank")
	}
}
