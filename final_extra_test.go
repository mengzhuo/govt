package govt

import (
	"strings"
	"testing"
)

func TestSetPaletteAll(t *testing.T) {
	term := newTest(2, 1)
	var p [256]Color
	p[1] = RGBColor(9, 8, 7)
	term.SetPalette(p)
	if r, g, b := term.PaletteColor(1).RGB(); r != 9 || g != 8 || b != 7 {
		t.Fatalf("palette = %d,%d,%d", r, g, b)
	}
}

func TestScrollbackLenAccessor(t *testing.T) {
	term := newTest(3, 1)
	feedTerm(term, "a\r\nb\r\nc")
	if term.ScrollbackLen() != 2 {
		t.Fatalf("scrollback = %d", term.ScrollbackLen())
	}
}

func TestResizeClampAndUnknownModes(t *testing.T) {
	term := newTest(4, 2)
	term.Resize(0, 0)
	if cols, rows := term.Size(); cols != 1 || rows != 1 {
		t.Fatalf("clamped size = %d,%d", cols, rows)
	}
	feedTerm(term, "\x1b[99h\x1b[99l\x1b[99m")
}

func TestEraseInsertDeleteEdges(t *testing.T) {
	term := newTest(5, 2)
	feedTerm(term, "abcde")
	feedTerm(term, "\x1b[1;1H\x1b[0X\x1b[99X")
	feedTerm(term, "\x1b[1;1H\x1b[0@\x1b[99@")
	feedTerm(term, "\x1b[1;1H\x1b[0P\x1b[99P")
	feedTerm(term, "\x1b[1;1H\x1b[0L\x1b[99L\x1b[0M\x1b[99M")
}

func TestResolveDefaultColor(t *testing.T) {
	term := newTest(2, 1)
	term.SetDefaultColors(RGBColor(1, 2, 3), RGBColor(4, 5, 6), RGBColor(7, 8, 9))
	r, g, b := term.ResolveColor(ColorDefault)
	if r != 1 || g != 2 || b != 3 {
		t.Fatalf("resolved default = %d,%d,%d", r, g, b)
	}
	if r, g, b := term.ResolveColor(RGBColor(10, 11, 12)); r != 10 || g != 11 || b != 12 {
		t.Fatalf("resolved rgb = %d,%d,%d", r, g, b)
	}
}

func TestNewScreenClamp(t *testing.T) {
	s := newScreen(0, 0, 0)
	if s.Cols() != 1 || s.Rows() != 1 {
		t.Fatalf("size = %d,%d", s.Cols(), s.Rows())
	}
}

func TestEndReflowPos(t *testing.T) {
	if p := endReflowPos(nil, 2, 4); !p.ok || p.row != 0 || p.col != 2 {
		t.Fatalf("empty = %+v", p)
	}
	rows := []Row{{Cells: make([]Cell, 4)}}
	if p := endReflowPos(rows, 2, 4); !p.ok || p.row != 1 || p.col != 2 {
		t.Fatalf("partial = %+v", p)
	}
	if p := endReflowPos(rows, 0, 4); !p.ok || p.row != 0 || p.col != 3 {
		t.Fatalf("full = %+v", p)
	}
}

func TestSGRStringBranches(t *testing.T) {
	var st Style
	st.SetUnderline(UnderlineDouble)
	if got := sgrString(st); !strings.Contains(got, "4:2") {
		t.Fatalf("double underline = %q", got)
	}
	st.SetUnderline(UnderlineDotted)
	if got := sgrString(st); !strings.Contains(got, "4:4") {
		t.Fatalf("dotted = %q", got)
	}
	st.SetUnderline(UnderlineDashed)
	if got := sgrString(st); !strings.Contains(got, "4:5") {
		t.Fatalf("dashed = %q", got)
	}
}
