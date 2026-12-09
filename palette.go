package govt

import "github.com/mengzhuo/govt/color"

// Palette is the xterm 256-color palette.
type Palette = color.Palette

// DefaultPalette returns the xterm 256-color palette.
func DefaultPalette() Palette { return color.DefaultPalette() }

var defaultPaletteValue = color.DefaultPalette()

func (t *Terminal) defaultPalette() {
	t.palette = &defaultPaletteValue
	t.defaultFG = RGBColor(0xe5, 0xe5, 0xe5)
	t.defaultBG = RGBColor(0x00, 0x00, 0x00)
	t.cursorColor = RGBColor(0xe5, 0xe5, 0xe5)
}

// PaletteColor returns palette entry i.
func (t *Terminal) PaletteColor(i int) Color {
	return t.palette[uint8(i)]
}

// PaletteRef returns the immutable active palette. Callers must not mutate it.
func (t *Terminal) PaletteRef() *Palette { return t.palette }

// SetPaletteColor replaces palette entry i.
func (t *Terminal) SetPaletteColor(i int, c Color) {
	if i < 0 || i > 255 {
		return
	}
	p := *t.palette
	p[i] = c
	t.palette = &p
	t.touch()
}

// DefaultForeground returns the default foreground color.
func (t *Terminal) DefaultForeground() Color { return t.defaultFG }

// DefaultBackground returns the default background color.
func (t *Terminal) DefaultBackground() Color { return t.defaultBG }

// CursorColor returns the current cursor color.
func (t *Terminal) CursorColor() Color { return t.cursorColor }

// PaletteSnapshot returns a copy of the active 256-color palette.
func (t *Terminal) PaletteSnapshot() Palette {
	var p Palette
	copy(p[:], t.palette[:])
	return p
}

// ResolveColor turns a Color into an RGB triple, resolving palette entries and
// the default foreground.
func (t *Terminal) ResolveColor(c Color) (r, g, b uint8) {
	return t.resolvePalette(c)
}

func parseColorSpec(spec string) (Color, bool) { return color.Parse(spec) }

func formatColor(c Color) string { return color.Format(c) }
