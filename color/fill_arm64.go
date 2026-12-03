//go:build arm64 && !purego && !goexperiment.simd

package color

// fillImpl uses NEON for the head and a Go loop for the tail.
func fillImpl(dst []RGBA, c RGBA) {
	n := len(dst)
	head := n &^ 3
	if head > 0 {
		fillRGBA_NEON(&dst[0], head, c.Packed())
	}
	for i := head; i < n; i++ {
		dst[i] = c
	}
}

// blendImpl uses NEON for the head and blendPixel for the tail.
func blendImpl(dst []RGBA, c RGBA) {
	src := uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16 | 0xff000000
	n := len(dst)
	head := n &^ 3
	if head > 0 {
		blendOverRGBA_NEON(&dst[0], head, src, uint32(c.A))
	}
	for i := head; i < n; i++ {
		dst[i] = blendPixel(dst[i], c)
	}
}

//go:noescape
func fillRGBA_NEON(dst *RGBA, n int, c uint32)

//go:noescape
func blendOverRGBA_NEON(dst *RGBA, n int, src uint32, alpha uint32)
