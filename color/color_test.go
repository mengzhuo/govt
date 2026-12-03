package color

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestColorMethods(t *testing.T) {
	cases := []struct {
		c    Color
		want string
	}{
		{Default, "default"},
		{PaletteColor(3), "palette:3"},
		{RGBColor(1, 2, 3), "#010203"},
		{Color(0x10000000), "invalid"},
	}
	for _, tc := range cases {
		if got := tc.c.String(); got != tc.want {
			t.Fatalf("String(%v) = %q", tc.c, got)
		}
	}
	if !Default.IsDefault() || PaletteColor(0).IsDefault() {
		t.Fatal("default")
	}
	if !PaletteColor(7).IsPalette() || PaletteColor(7).IsRGB() {
		t.Fatal("palette")
	}
	if !RGBColor(0, 0, 0).IsRGB() || RGBColor(0, 0, 0).IsPalette() {
		t.Fatal("rgb")
	}
	if PaletteColor(200).PaletteIndex() != 200 {
		t.Fatal("index")
	}
	if r, g, b := RGBColor(9, 8, 7).RGB(); r != 9 || g != 8 || b != 7 {
		t.Fatal("rgb components")
	}
}

func TestParse(t *testing.T) {
	ok := []struct {
		spec    string
		r, g, b uint8
	}{
		{"#abc", 0xaa, 0xbb, 0xcc},
		{"#a1b2c3", 0xa1, 0xb2, 0xc3},
		{"rgb:1/2/3", 0x11, 0x22, 0x33},
		{"rgb:ff/00/80", 0xff, 0x00, 0x80},
		{"rgb:fff/000/fff", 0xff, 0x00, 0xff},
		{"rgb:ffff/0000/ffff", 0xff, 0x00, 0xff},
		{"red", 0xff, 0x00, 0x00},
		{"  BLUE ", 0x00, 0x00, 0xff},
	}
	for _, tc := range ok {
		c, good := Parse(tc.spec)
		if !good {
			t.Fatalf("%q rejected", tc.spec)
		}
		r, g, b := c.RGB()
		if r != tc.r || g != tc.g || b != tc.b {
			t.Fatalf("%q = %d,%d,%d", tc.spec, r, g, b)
		}
	}
	for _, bad := range []string{"", "bogus", "#12", "#12345", "rgb:1/2", "rgb:12/xx/34", "rgb:12345/0/0"} {
		if _, good := Parse(bad); good {
			t.Fatalf("%q accepted", bad)
		}
	}
}

func TestFormat(t *testing.T) {
	if got := Format(Default); got != "rgb:0000/0000/0000" {
		t.Fatalf("default = %q", got)
	}
	if got := Format(PaletteColor(1)); got != "rgb:0000/0000/0000" {
		t.Fatalf("palette = %q", got)
	}
	if got := Format(RGBColor(1, 2, 3)); got != "rgb:0101/0202/0303" {
		t.Fatalf("rgb = %q", got)
	}
}

func TestPaletteValuesAndAccessors(t *testing.T) {
	p := DefaultPalette()
	cases := []struct {
		index   int
		r, g, b uint8
	}{
		{0, 0, 0, 0}, {1, 0xcd, 0, 0}, {7, 0xe5, 0xe5, 0xe5},
		{21, 0, 0, 0xff}, {196, 0xff, 0, 0}, {231, 0xff, 0xff, 0xff},
		{232, 8, 8, 8}, {255, 238, 238, 238},
	}
	for _, c := range cases {
		r, g, b := p.Get(c.index).RGB()
		if r != c.r || g != c.g || b != c.b {
			t.Fatalf("palette[%d] = %d,%d,%d", c.index, r, g, b)
		}
	}
	if p.Get(-1) != Default || p.Get(256) != Default {
		t.Fatal("palette bounds")
	}
	p.Set(1, RGBColor(1, 2, 3))
	if r, _, _ := p.Get(1).RGB(); r != 1 {
		t.Fatal("palette set")
	}
	p.Set(-1, RGBColor(9, 9, 9))
	p.Set(300, RGBColor(9, 9, 9))
}

func TestFill(t *testing.T) {
	for n := 0; n < 40; n++ {
		dst := make([]RGBA, n)
		c := RGBAFrom(1, 2, 3, 4)
		Fill(dst, c)
		for i := range dst {
			if dst[i] != c {
				t.Fatalf("n=%d i=%d got %+v", n, i, dst[i])
			}
		}
	}
}

func TestBlendOverMatchesScalar(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	alphas := []uint8{0, 1, 2, 63, 64, 127, 128, 200, 254, 255}
	for n := 0; n < 40; n++ {
		for _, a := range alphas {
			dst := make([]RGBA, n)
			for i := range dst {
				dst[i] = RGBA{
					R: uint8(rng.Intn(256)),
					G: uint8(rng.Intn(256)),
					B: uint8(rng.Intn(256)),
					A: uint8(rng.Intn(256)),
				}
			}
			scalar := append([]RGBA(nil), dst...)
			c := RGBA{R: uint8(rng.Intn(256)), G: uint8(rng.Intn(256)), B: uint8(rng.Intn(256)), A: a}
			BlendOver(dst, c)
			blendScalar(scalar, c)
			if !reflect.DeepEqual(dst, scalar) {
				for i := range dst {
					if dst[i] != scalar[i] {
						t.Fatalf("n=%d a=%d i=%d got %+v want %+v", n, a, i, dst[i], scalar[i])
					}
				}
			}
		}
	}
}

func TestBlendOverLargeMatchesScalar(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	dst := make([]RGBA, 4099)
	for i := range dst {
		dst[i] = RGBA{R: uint8(rng.Intn(256)), G: uint8(rng.Intn(256)), B: uint8(rng.Intn(256)), A: uint8(rng.Intn(256))}
	}
	scalar := append([]RGBA(nil), dst...)
	c := RGBA{R: 10, G: 20, B: 30, A: 77}
	BlendOver(dst, c)
	blendScalar(scalar, c)
	if !reflect.DeepEqual(dst, scalar) {
		t.Fatal("large blend mismatch")
	}
}

func TestBlendOverEdges(t *testing.T) {
	dst := []RGBA{{1, 2, 3, 4}, {5, 6, 7, 8}}
	orig := append([]RGBA(nil), dst...)
	BlendOver(nil, RGBA{1, 2, 3, 4})
	BlendOver(dst, RGBA{9, 8, 7, 0})
	if !reflect.DeepEqual(dst, orig) {
		t.Fatal("alpha 0 should not change dst")
	}
	BlendOver(dst, RGBA{9, 8, 7, 255})
	if dst[0] != (RGBA{9, 8, 7, 255}) || dst[1] != (RGBA{9, 8, 7, 255}) {
		t.Fatalf("alpha 255 = %+v", dst)
	}
}

func BenchmarkFill(b *testing.B) {
	buf := make([]RGBA, 1<<16)
	c := RGBA{R: 1, G: 2, B: 3, A: 255}
	b.SetBytes(int64(len(buf) * 4))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Fill(buf, c)
	}
}

func BenchmarkBlendOverScalar(b *testing.B) {
	buf := make([]RGBA, 1<<16)
	for i := range buf {
		buf[i] = RGBA{R: uint8(i), G: uint8(i >> 1), B: uint8(i >> 2), A: 255}
	}
	c := RGBA{R: 200, G: 100, B: 50, A: 128}
	b.SetBytes(int64(len(buf) * 4))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		blendScalar(buf, c)
	}
}

func BenchmarkFillScalar(b *testing.B) {
	buf := make([]RGBA, 1<<16)
	c := RGBA{R: 1, G: 2, B: 3, A: 255}
	b.SetBytes(int64(len(buf) * 4))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fillScalar(buf, c)
	}
}

func BenchmarkBlendOver(b *testing.B) {
	buf := make([]RGBA, 1<<16)
	for i := range buf {
		buf[i] = RGBA{R: uint8(i), G: uint8(i >> 1), B: uint8(i >> 2), A: 255}
	}
	c := RGBA{R: 200, G: 100, B: 50, A: 128}
	b.SetBytes(int64(len(buf) * 4))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		BlendOver(buf, c)
	}
}
func TestBlendOverOffset(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	buf := make([]RGBA, 64)
	for i := range buf {
		buf[i] = RGBA{R: uint8(rng.Intn(256)), G: uint8(rng.Intn(256)), B: uint8(rng.Intn(256)), A: uint8(rng.Intn(256))}
	}
	want := append([]RGBA(nil), buf...)
	c := RGBA{R: 1, G: 2, B: 3, A: 99}
	BlendOver(buf[1:33], c)
	blendScalar(want[1:33], c)
	if !reflect.DeepEqual(buf, want) {
		t.Fatal("offset blend mismatch")
	}
}
