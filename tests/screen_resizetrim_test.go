package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestScreenResizeLessRowsTrimBlank(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD")
	scr := term.Screen()
	for y := 1; y < scr.Rows(); y++ {
		for x := 0; x < scr.Cols(); x++ {
			c := scr.Row(y).Cells[x]
			c.Style.BG = RGBColor(255, 0, 0)
			scr.Row(y).Cells[x] = c
		}
	}
	cursor := term.Cursor()
	term.Resize(6, 2)
	if c := term.Cursor(); c.X != cursor.X || c.Y != cursor.Y {
		t.Fatalf("cursor = %+v want %+v", c, cursor)
	}
	if got := viewportText(term); got != "1ABCD" {
		t.Fatalf("text = %q", got)
	}
}

func TestScreenResizeMoreRowsTrimBlank(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD")
	cursor := term.Cursor()
	term.Resize(10, 7)
	if c := term.Cursor(); c.X != cursor.X || c.Y != cursor.Y {
		t.Fatalf("cursor = %+v want %+v", c, cursor)
	}
	if got := viewportText(term); got != "1ABCD" {
		t.Fatalf("text = %q", got)
	}
}
