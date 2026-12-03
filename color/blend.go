package color

// Fill sets every pixel in dst to c.
func Fill(dst []RGBA, c RGBA) {
	fillImpl(dst, c)
}

// BlendOver blends a uniform source color c over dst, in place. c.A is the
// coverage (source-over); the source color itself is treated as opaque, so an
// opaque dst stays opaque. dst is assumed to be a straight-alpha buffer.
//
// The operation is vectorized on amd64 and has an equivalent pure-Go
// implementation elsewhere.
func BlendOver(dst []RGBA, c RGBA) {
	if len(dst) == 0 || c.A == 0 {
		return
	}
	if c.A == 255 {
		fillImpl(dst, RGBA{R: c.R, G: c.G, B: c.B, A: 255})
		return
	}
	blendImpl(dst, c)
}

// blendPixel is the reference implementation of one source-over pixel.
func blendPixel(dst, src RGBA) RGBA {
	a := uint32(src.A)
	if a == 0 {
		return dst
	}
	if a == 255 {
		return src
	}
	inv := 255 - a
	div := func(s, d uint8) uint8 {
		x := uint32(s)*a + uint32(d)*inv
		return uint8((x + 1 + (x >> 8)) >> 8)
	}
	return RGBA{
		R: div(src.R, dst.R),
		G: div(src.G, dst.G),
		B: div(src.B, dst.B),
		A: div(255, dst.A),
	}
}

// blendScalar is the reference implementation used by tests and non-amd64
// builds.
func blendScalar(dst []RGBA, c RGBA) {
	for i := range dst {
		dst[i] = blendPixel(dst[i], c)
	}
}

func fillScalar(dst []RGBA, c RGBA) {
	for i := range dst {
		dst[i] = c
	}
}
