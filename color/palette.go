package color

// Palette is the xterm 256-color palette.
type Palette [256]Color

// DefaultPalette returns the xterm 256-color palette: 16 system colors, a
// 6x6x6 color cube, and 24 grayscale entries.
func DefaultPalette() Palette {
	var p Palette
	base := [16][3]uint8{
		{0x00, 0x00, 0x00}, {0xcd, 0x00, 0x00}, {0x00, 0xcd, 0x00}, {0xcd, 0xcd, 0x00},
		{0x00, 0x00, 0xee}, {0xcd, 0x00, 0xcd}, {0x00, 0xcd, 0xcd}, {0xe5, 0xe5, 0xe5},
		{0x7f, 0x7f, 0x7f}, {0xff, 0x00, 0x00}, {0x00, 0xff, 0x00}, {0xff, 0xff, 0x00},
		{0x5c, 0x5c, 0xff}, {0xff, 0x00, 0xff}, {0x00, 0xff, 0xff}, {0xff, 0xff, 0xff},
	}
	for i, c := range base {
		p[i] = RGBColor(c[0], c[1], c[2])
	}
	levels := []uint8{0, 95, 135, 175, 215, 255}
	for r := 0; r < 6; r++ {
		for g := 0; g < 6; g++ {
			for b := 0; b < 6; b++ {
				p[16+r*36+g*6+b] = RGBColor(levels[r], levels[g], levels[b])
			}
		}
	}
	for i := 0; i < 24; i++ {
		v := uint8(8 + i*10)
		p[232+i] = RGBColor(v, v, v)
	}
	return p
}

// Get returns palette entry i, or Default if i is out of range.
func (p *Palette) Get(i int) Color {
	if i < 0 || i > 255 {
		return Default
	}
	return p[i]
}

// Set replaces palette entry i.
func (p *Palette) Set(i int, c Color) {
	if i >= 0 && i <= 255 {
		p[i] = c
	}
}
