package govt

import "github.com/mengzhuo/govt/color"

// Color is a terminal color: default, a 256-color palette index, or 24-bit
// RGB. The zero value is ColorDefault.
type Color = color.Color

// ColorDefault is the terminal default color.
const ColorDefault = color.Default

// PaletteColor returns a color referring to index in the terminal palette.
func PaletteColor(index uint8) Color { return color.PaletteColor(index) }

// RGBColor returns a 24-bit RGB color.
func RGBColor(r, g, b uint8) Color { return color.RGBColor(r, g, b) }
