package color

// RGBA is an 8-bit straight-alpha color used by renderers.
type RGBA struct {
	R, G, B, A uint8
}

// Packed returns the color as R | G<<8 | B<<16 | A<<24.
func (c RGBA) Packed() uint32 {
	return uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16 | uint32(c.A)<<24
}

// RGBAFrom returns an RGBA color.
func RGBAFrom(r, g, b, a uint8) RGBA { return RGBA{R: r, G: g, B: b, A: a} }
