package govt

import "testing"

func TestGhosttyTerminalAltCursorStyle(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[38:2::255:0:127m\x1b[?47hA")
	if c := term.Cell(0, 0); c.Rune != 'A' || c.Style.FG != RGBColor(255, 0, 127) {
		t.Fatalf("alt cell = %+v", c)
	}
	term.WriteString("\x1b[38:2::0:255:0m\x1b[?47lB")
	if c := term.Cell(1, 0); c.Rune != 'B' || c.Style.FG != RGBColor(255, 0, 127) {
		t.Fatalf("primary cell = %+v cell0=%+v text=%q", c, term.Cell(0, 0), ghosttyViewportText(term))
	}
}

func TestGhosttyTerminalAlt1047CursorStyle(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[38:2::255:0:127m\x1b[?1047hA")
	if c := term.Cell(0, 0); c.Rune != 'A' || c.Style.FG != RGBColor(255, 0, 127) {
		t.Fatalf("alt = %+v", c)
	}
	term.WriteString("\x1b[38:2::0:255:0m\x1b[?1047lB")
	if c := term.Cell(1, 0); c.Rune != 'B' || c.Style.FG != RGBColor(255, 0, 127) {
		t.Fatalf("primary = %+v", c)
	}
}

func TestGhosttyTerminalAlt1049CursorStyle(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[38:2::255:0:127m\x1b[?1049hA")
	term.WriteString("\x1b[38:2::0:255:0m\x1b[?1049lB")
	if c := term.Cell(0, 0); c.Rune != 'B' || c.Style.FG != RGBColor(255, 0, 127) {
		t.Fatalf("primary = %+v cell1=%+v", c, term.Cell(1, 0))
	}
}
