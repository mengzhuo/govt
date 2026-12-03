package govt

import "testing"

func TestGhosttyScreenRegionScrollBold(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("\x1b[1m1ABCD\x1b[0m\r\n2EFGH\r\n3IJKL")
	term.WriteString("\x1b[3;1H")
	term.Screen().CursorScrollRegionUp(2)
	if got := ghosttyViewportText(term); got != "2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			if term.Cell(x, y).Style.Attrs != 0 {
				t.Fatalf("cell %d,%d styled", x, y)
			}
		}
	}
}

func TestGhosttyScreenRegionScrollLink(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("\x1b]8;;https://a\x1b\\1ABCD\x1b]8;;\x1b\\\r\n2EFGH\r\n3IJKL")
	term.WriteString("\x1b[3;1H")
	term.Screen().CursorScrollRegionUp(2)
	if got := ghosttyViewportText(term); got != "2EFGH\n3IJKL" {
		t.Fatalf("text = %q", got)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if term.Cell(x, y).Link != 0 {
				t.Fatalf("cell %d,%d has link", x, y)
			}
		}
	}
}

func TestGhosttyScreenRegionScrollBottomStyle(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 3, MaxScrollback: -1})
	term.WriteString("1ABCD\r\n2EFGH\r\n\x1b[48:2::9:8:7m3IJKL\x1b[0m")
	term.WriteString("\x1b[3;1H")
	term.Screen().CursorScrollRegionUp(2)
	if got := term.Cell(0, 1).Style.BG; got != RGBColor(9, 8, 7) {
		t.Fatalf("bg = %v", got)
	}
}
