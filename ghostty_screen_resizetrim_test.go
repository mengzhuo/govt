package govt

import "testing"

func TestGhosttyScreenResizeLessRowsTrimBlank(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD")
	scr := term.Screen()
	for y := 1; y < scr.rows; y++ {
		for x := 0; x < scr.cols; x++ {
			c := scr.lines[y].Cells[x]
			c.Style.BG = RGBColor(255, 0, 0)
			scr.lines[y].Cells[x] = c
		}
	}
	cursor := term.Cursor()
	term.Resize(6, 2)
	if c := term.Cursor(); c.X != cursor.X || c.Y != cursor.Y {
		t.Fatalf("cursor = %+v want %+v", c, cursor)
	}
	if got := ghosttyViewportText(term); got != "1ABCD" {
		t.Fatalf("text = %q", got)
	}
}

func TestGhosttyScreenResizeMoreRowsTrimBlank(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD")
	cursor := term.Cursor()
	term.Resize(10, 7)
	if c := term.Cursor(); c.X != cursor.X || c.Y != cursor.Y {
		t.Fatalf("cursor = %+v want %+v", c, cursor)
	}
	if got := ghosttyViewportText(term); got != "1ABCD" {
		t.Fatalf("text = %q", got)
	}
}
