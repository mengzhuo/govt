//go:build riscv64

package color

// fillImpl uses 64-bit word stores on riscv64.
func fillImpl(dst []RGBA, c RGBA) { fillWords(dst, c) }

// blendImpl uses the portable scalar implementation on riscv64.
func blendImpl(dst []RGBA, c RGBA) { blendScalar(dst, c) }
