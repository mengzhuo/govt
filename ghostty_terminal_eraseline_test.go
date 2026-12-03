package govt

import "testing"

func TestGhosttyTerminalEraseLineRight(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[1;3H\x1b[K")
	if got := ghosttyScreenText(term, true); got != "AB" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseLineRightPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[KB")
	if got := ghosttyScreenText(term, true); got != "ABCDB" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseLineRightWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE123\x1b[1;1H\x1b[KX")
	if got := ghosttyScreenText(term, true); got != "X\n123" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseLineRightBackground(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[1;2H\x1b[48:2::255:0:0m\x1b[K")
	for x := 1; x < 5; x++ {
		if got := term.Cell(x, 0).Style.BG; got != RGBColor(255, 0, 0) {
			t.Fatalf("cell %d bg = %v", x, got)
		}
	}
}

func TestGhosttyTerminalEraseLineLeft(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[1;3H\x1b[1K")
	if got := ghosttyScreenText(term, true); got != "   DE" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseLineLeftPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[1KB")
	if got := ghosttyScreenText(term, true); got != "    B" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseLineComplete(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[2K")
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseLineCompleteBackground(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[1;2H\x1b[48:2::255:0:0m\x1b[2K")
	if got := ghosttyScreenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
	for x := 0; x < 5; x++ {
		if got := term.Cell(x, 0).Style.BG; got != RGBColor(255, 0, 0) {
			t.Fatalf("cell %d bg = %v", x, got)
		}
	}
}

func TestGhosttyTerminalEraseLineCompleteWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE123\x1b[1;1H\x1b[2KX")
	term.Resize(10, 5)
	if got := ghosttyScreenText(term, true); got != "X\n123" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseLineRightWide(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("AB橋DE\x1b[1;4H\x1b[K")
	if got := ghosttyScreenText(term, true); got != "AB" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyTerminalEraseLineLeftWide(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("AB橋DE\x1b[1;3H\x1b[1K")
	if got := ghosttyScreenText(term, true); got != "    DE" {
		t.Fatalf("text = %q", got)
	}
}
