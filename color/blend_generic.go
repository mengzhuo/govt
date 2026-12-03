//go:build (!amd64 && !riscv64 && !arm64) || ((amd64 || arm64) && purego)

package color

func fillImpl(dst []RGBA, c RGBA) { fillScalar(dst, c) }

func blendImpl(dst []RGBA, c RGBA) { blendScalar(dst, c) }
