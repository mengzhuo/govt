package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

// Ghostty: "Screen: cursorScrollRegionUp simple"
func TestScreenCursorScrollRegionUp(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5, MaxScrollback: -1})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL\r\n4MNOP\r\n5QRST")
	term.WriteString("\x1b[3;2H")
	term.Screen().CursorScrollRegionUp(2)
	if c := term.Cursor(); c.X != 1 || c.Y != 2 {
		t.Fatalf("cursor = %+v", c)
	}
	if got := screenText(term, false); got != "2EFGH\n3IJKL\n\n4MNOP\n5QRST" {
		t.Fatalf("text = %q", got)
	}
}

// Ghostty: "Screen: cursorScrollRegionUp region spans pages with background SGR"
func TestScreenCursorScrollRegionUpBackground(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD\r\n2EFGH\r\n3IJKL")
	term.WriteString("\x1b[3;1H")
	term.WriteString("\x1b[48:2::255:0:0m")
	term.Screen().CursorScrollRegionUp(2)
	for x := 0; x < 5; x++ {
		if got := term.Cell(x, 2).Style.BG; got != RGBColor(255, 0, 0) {
			t.Fatalf("cell %d bg = %v", x, got)
		}
	}
}

// Ghostty: "Screen: cursorScrollRegionUp with styled erased row"
func TestScreenCursorScrollRegionUpStyled(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("\x1b[1m1ABCD\x1b[0m\r\n2EFGH\r\n3IJKL")
	term.WriteString("\x1b[3;1H")
	term.Screen().CursorScrollRegionUp(2)
	if got := screenText(term, false); got != "2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
}
