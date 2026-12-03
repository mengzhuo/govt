// Package color provides terminal color values, palettes, parsing and
// renderer-facing RGBA operations.
//
// It is independent of the govt terminal core so renderers and other terminal
// libraries can use it directly.
package color

import "fmt"

// Color is a terminal color: default, a 256-color palette index, or 24-bit
// RGB. The zero value is Default.
type Color uint32

const (
	// Default means "use the terminal default".
	Default Color = 0

	paletteFlag Color = 0x80000000
	rgbFlag     Color = 0x40000000
	valueMask   Color = 0x00ffffff
)

// PaletteColor returns a color referring to index in a 256-color palette.
func PaletteColor(index uint8) Color {
	return paletteFlag | Color(index)
}

// RGBColor returns a 24-bit RGB color.
func RGBColor(r, g, b uint8) Color {
	return rgbFlag | Color(r)<<16 | Color(g)<<8 | Color(b)
}

// IsDefault reports whether c means "use the default color".
func (c Color) IsDefault() bool { return c == Default }

// IsPalette reports whether c refers to a palette entry.
func (c Color) IsPalette() bool { return c&0xc0000000 == paletteFlag }

// IsRGB reports whether c is a 24-bit RGB color.
func (c Color) IsRGB() bool { return c&0xc0000000 == rgbFlag }

// PaletteIndex returns the palette index, or 0 if c is not a palette color.
func (c Color) PaletteIndex() uint8 { return uint8(c & valueMask) }

// RGB returns the 8-bit RGB components, or zero values if c is not RGB.
func (c Color) RGB() (r, g, b uint8) {
	v := c & valueMask
	return uint8(v >> 16), uint8(v >> 8), uint8(v)
}

func (c Color) String() string {
	switch {
	case c.IsDefault():
		return "default"
	case c.IsPalette():
		return fmt.Sprintf("palette:%d", c.PaletteIndex())
	case c.IsRGB():
		r, g, b := c.RGB()
		return fmt.Sprintf("#%02x%02x%02x", r, g, b)
	default:
		return "invalid"
	}
}
