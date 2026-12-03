//go:build amd64 && !purego

package color

import "github.com/mengzhuo/govt/internal/cpu"

// fillImpl uses AVX2 when available, otherwise SSE2, with a Go loop for the
// tail.
func fillImpl(dst []RGBA, c RGBA) {
	n := len(dst)
	if cpu.HasAVX2 {
		head := n &^ 7
		if head > 0 {
			fillRGBA_AVX2(&dst[0], head, c.Packed())
		}
		for i := head; i < n; i++ {
			dst[i] = c
		}
		return
	}
	head := n &^ 3
	if head > 0 {
		fillRGBA(&dst[0], head, c.Packed())
	}
	for i := head; i < n; i++ {
		dst[i] = c
	}
}

// blendImpl uses AVX2 when available, otherwise SSE2, with blendPixel for the
// tail.
func blendImpl(dst []RGBA, c RGBA) {
	src := uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16 | 0xff000000
	n := len(dst)
	if cpu.HasAVX2 {
		head := n &^ 7
		if head > 0 {
			blendOverRGBA_AVX2(&dst[0], head, src, uint32(c.A))
		}
		for i := head; i < n; i++ {
			dst[i] = blendPixel(dst[i], c)
		}
		return
	}
	head := n &^ 3
	if head > 0 {
		blendOverRGBA(&dst[0], head, src, uint32(c.A))
	}
	for i := head; i < n; i++ {
		dst[i] = blendPixel(dst[i], c)
	}
}

//go:noescape
func fillRGBA(dst *RGBA, n int, c uint32)

//go:noescape
func blendOverRGBA(dst *RGBA, n int, src uint32, alpha uint32)

//go:noescape
func fillRGBA_AVX2(dst *RGBA, n int, c uint32)

//go:noescape
func blendOverRGBA_AVX2(dst *RGBA, n int, src uint32, alpha uint32)
