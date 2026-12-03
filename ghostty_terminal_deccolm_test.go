package govt

import "testing"

func TestGhosttyTerminalDECCOLMNoMode40(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?3h")
	term.DECCOLM(132)
	cols, rows := term.Size()
	if cols != 5 || rows != 5 || term.DECMode(3) {
		t.Fatalf("size=%dx%d mode3=%v", cols, rows, term.DECMode(3))
	}
}

func TestGhosttyTerminalDECCOLMUnset(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?40h")
	term.DECCOLM(80)
	cols, rows := term.Size()
	if cols != 80 || rows != 5 {
		t.Fatalf("size=%dx%d", cols, rows)
	}
}

func TestGhosttyTerminalDECCOLMWrap(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("ABCDE\x1b[?40h")
	term.DECCOLM(80)
	if term.Cursor().PendingWrap {
		t.Fatal("pending wrap remains")
	}
}

func TestGhosttyTerminalDECCOLMBG(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[48:2::255:0:0m\x1b[?40h")
	term.DECCOLM(80)
	if got := term.Cell(0, 0).Style.BG; got != RGBColor(255, 0, 0) {
		t.Fatalf("bg = %v", got)
	}
}

func TestGhosttyTerminalDECCOLMRegion(t *testing.T) {
	term := New(Options{Cols: 5, Rows: 5})
	term.WriteString("\x1b[?69h\x1b[2;3r\x1b[3;5s\x1b[?40h")
	term.DECCOLM(80)
	top, bottom, left, right := term.Screen().Margins()
	if top != 0 || bottom != 4 || left != 0 || right != 79 || !term.DECMode(69) {
		t.Fatalf("margins = %d,%d,%d,%d mode69=%v", top, bottom, left, right, term.DECMode(69))
	}
}
