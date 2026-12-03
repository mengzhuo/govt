package govt

import "testing"

// Ghostty: "Terminal: input with no control characters"
func TestGhosttyTerminalInputPlain(t *testing.T) {
	term := New(Options{Cols: 40, Rows: 40})
	term.WriteString("hello")
	if c := term.Cursor(); c.X != 5 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := ghosttyScreenText(term, false); got != "hello" {
		t.Fatalf("text = %q", got)
	}
}

// Ghostty: "Terminal: input with basic wraparound"
func TestGhosttyTerminalWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 40})
	term.WriteString("helloworldabc12")
	if got := ghosttyScreenText(term, false); got != "hello\nworld\nabc12" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 4 || c.Y != 2 || !c.PendingWrap {
		t.Fatalf("cursor = %+v", c)
	}
}

// Ghostty: "Terminal: input that forces scroll"
func TestGhosttyTerminalForceScroll(t *testing.T) {
	term := New(Options{Cols: 1, Rows: 5})
	term.WriteString("abcdef")
	if got := ghosttyScreenText(term, true); got != "b\nc\nd\ne\nf" {
		t.Fatalf("text = %q", got)
	}
	if c := term.Cursor(); c.X != 0 || c.Y != 4 {
		t.Fatalf("cursor = %+v", c)
	}
}

// Ghostty: "Terminal: zero-width character at start"
func TestGhosttyTerminalZeroWidthStart(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("\u200d")
	if c := term.Cursor(); c.X != 0 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if !term.Cell(0, 0).IsBlank() {
		t.Fatalf("cell = %+v", term.Cell(0, 0))
	}
}

// Ghostty: "Terminal: print single very long line"
func TestGhosttyTerminalLongLine(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	for i := 0; i < 1000; i++ {
		term.WriteString("x")
	}
}

// Ghostty: "Terminal: print wide char"
func TestGhosttyTerminalWideChar(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("😀")
	if c := term.Cursor(); c.X != 2 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(0, 0); c.Rune != '😀' || !c.Wide {
		t.Fatalf("head = %+v", c)
	}
	if c := term.Cell(1, 0); !c.Cont {
		t.Fatalf("tail = %+v", c)
	}
}

// Ghostty: "Terminal: print wide char at edge creates spacer head"
func TestGhosttyTerminalWideAtEdge(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 10})
	term.WriteString("\x1b[1;10H😀")
	if c := term.Cursor(); c.X != 2 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(9, 0); !c.Cont {
		t.Fatalf("spacer head = %+v", c)
	}
	if c := term.Cell(0, 1); c.Rune != '😀' || !c.Wide {
		t.Fatalf("wide = %+v", c)
	}
	if c := term.Cell(1, 1); !c.Cont {
		t.Fatalf("tail = %+v", c)
	}
}

// Ghostty: "Terminal: print wide char in single-width terminal"
func TestGhosttyTerminalWideSingleColumn(t *testing.T) {
	term := New(Options{Cols: 1, Rows: 80})
	term.WriteString("😀")
	if c := term.Cursor(); c.X != 0 || c.Y != 0 || !c.PendingWrap {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(0, 0); c.Rune != 0 || c.Wide || c.Cont {
		t.Fatalf("cell = %+v", c)
	}
}

// Ghostty: "Terminal: print over wide char at 0,0"
func TestGhosttyTerminalOverWide(t *testing.T) {
	term := New(Options{Cols: 80, Rows: 80})
	term.WriteString("😀\x1b[HA")
	if c := term.Cursor(); c.X != 1 || c.Y != 0 {
		t.Fatalf("cursor = %+v", c)
	}
	if c := term.Cell(0, 0); c.Rune != 'A' || c.Wide || c.Cont {
		t.Fatalf("head = %+v", c)
	}
	if c := term.Cell(1, 0); c.Rune != 0 || c.Wide || c.Cont {
		t.Fatalf("tail = %+v", c)
	}
}
