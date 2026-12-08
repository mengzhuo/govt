package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestTerminalEraseLineRight(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[1;3H\x1b[K")
	if got := screenText(term, true); got != "AB" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseLineRightPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[KB")
	if got := screenText(term, true); got != "ABCDB" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseLineRightWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE123\x1b[1;1H\x1b[KX")
	if got := screenText(term, true); got != "X\n123" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseLineRightBackground(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[1;2H\x1b[48:2::255:0:0m\x1b[K")
	for x := 1; x < 5; x++ {
		if got := term.Cell(x, 0).Style.BG; got != RGBColor(255, 0, 0) {
			t.Fatalf("cell %d bg = %v", x, got)
		}
	}
}

func TestTerminalEraseLineLeft(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[1;3H\x1b[1K")
	if got := screenText(term, true); got != "   DE" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseLineLeftPending(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[1KB")
	if got := screenText(term, true); got != "    B" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseLineComplete(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[2K")
	if got := screenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseLineCompleteBackground(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[1;2H\x1b[48:2::255:0:0m\x1b[2K")
	if got := screenText(term, true); got != "" {
		t.Fatalf("text = %q", got)
	}
	for x := 0; x < 5; x++ {
		if got := term.Cell(x, 0).Style.BG; got != RGBColor(255, 0, 0) {
			t.Fatalf("cell %d bg = %v", x, got)
		}
	}
}

func TestTerminalEraseLineCompleteWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE123\x1b[1;1H\x1b[2KX")
	term.Resize(10, 5)
	if got := screenText(term, true); got != "X\n123" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseLineRightWide(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("AB橋DE\x1b[1;4H\x1b[K")
	if got := screenText(term, true); got != "AB" {
		t.Fatalf("text = %q", got)
	}
}

func TestTerminalEraseLineLeftWide(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("AB橋DE\x1b[1;3H\x1b[1K")
	if got := screenText(term, true); got != "    DE" {
		t.Fatalf("text = %q", got)
	}
}
