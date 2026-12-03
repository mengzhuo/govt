package govt

import (
	"fmt"
	"testing"
)

func TestXterm256SGRAllIndices(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 2})
	for i := 0; i < 256; i++ {
		term.Reset()
		feedTerm(term, fmt.Sprintf("\x1b[38;5;%dmX", i))
		fg := term.Cell(0, 0).Style.FG
		if !fg.IsPalette() || int(fg.PaletteIndex()) != i {
			t.Fatalf("fg index %d: %v", i, fg)
		}
		term.Reset()
		feedTerm(term, fmt.Sprintf("\x1b[48;5;%dmX", i))
		bg := term.Cell(0, 0).Style.BG
		if !bg.IsPalette() || int(bg.PaletteIndex()) != i {
			t.Fatalf("bg index %d: %v", i, bg)
		}
	}
}

func TestXterm256ColonForm(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 2})
	feedTerm(term, "\x1b[38:5:196mX")
	fg := term.Cell(0, 0).Style.FG
	if !fg.IsPalette() || fg.PaletteIndex() != 196 {
		t.Fatalf("fg = %v", fg)
	}
}

func TestXterm256PaletteValues(t *testing.T) {
	pal := DefaultPalette()
	cases := []struct {
		index   int
		r, g, b uint8
	}{
		{0, 0, 0, 0},
		{1, 0xcd, 0, 0},
		{7, 0xe5, 0xe5, 0xe5},
		{16, 0, 0, 0},
		{21, 0, 0, 0xff},
		{46, 0, 0xff, 0},
		{196, 0xff, 0, 0},
		{231, 0xff, 0xff, 0xff},
		{232, 8, 8, 8},
		{255, 238, 238, 238},
	}
	for _, c := range cases {
		r, g, b := pal[c.index].RGB()
		if r != c.r || g != c.g || b != c.b {
			t.Fatalf("palette[%d] = %d,%d,%d, want %d,%d,%d", c.index, r, g, b, c.r, c.g, c.b)
		}
	}
}

func TestXterm256Resolve(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 2})
	term.SetPaletteColor(196, RGBColor(1, 2, 3))
	r, g, b := term.ResolveColor(PaletteColor(196))
	if r != 1 || g != 2 || b != 3 {
		t.Fatalf("resolve = %d,%d,%d", r, g, b)
	}
}

func TestXterm256SGROutput(t *testing.T) {
	st := Style{FG: PaletteColor(196), BG: PaletteColor(21)}
	got := st.SGR()
	want := "0;38:5:196;48:5:21m"
	if got != want {
		t.Fatalf("SGR = %q, want %q", got, want)
	}
}

func TestTruecolorSGR(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 2})
	feedTerm(term, "\x1b[38;2;300;10;20mX")
	fg := term.Cell(0, 0).Style.FG
	r, g, b := fg.RGB()
	if !fg.IsRGB() || r != 255 || g != 10 || b != 20 {
		t.Fatalf("fg = %v (%d,%d,%d)", fg, r, g, b)
	}
	term.Reset()
	feedTerm(term, "\x1b[38:2::1:2:3mX")
	r, g, b = term.Cell(0, 0).Style.FG.RGB()
	if r != 1 || g != 2 || b != 3 {
		t.Fatalf("colon fg = %d,%d,%d", r, g, b)
	}
}

func TestPaletteIndexOutOfRange(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 2})
	feedTerm(term, "\x1b[31m\x1b[38;5;300mX")
	fg := term.Cell(0, 0).Style.FG
	if !fg.IsPalette() || fg.PaletteIndex() != 1 {
		t.Fatalf("out-of-range index changed fg: %v", fg)
	}
}

func TestOSC4SetAndQuery(t *testing.T) {
	term := New(Options{Cols: 2, Rows: 2})
	feedTerm(term, "\x1b]4;196;rgb:01/02/03\x1b\\")
	r, g, b := term.ResolveColor(PaletteColor(196))
	if r != 1 || g != 2 || b != 3 {
		t.Fatalf("osc4 set = %d,%d,%d", r, g, b)
	}
	feedTerm(term, "\x1b]4;196;?\x1b\\")
	if got := string(term.TakeResponses()); got != "\x1b]4;196;rgb:0101/0202/0303\x1b\\" {
		t.Fatalf("osc4 query = %q", got)
	}
}
