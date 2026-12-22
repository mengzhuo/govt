//go:build arm64 && !purego

package cellfill

import "unsafe"

const haveSIMD = true

// NEON is mandatory on arm64, so no runtime feature check is needed.
func cpuOK() bool { return true }

func fillCells(dst unsafe.Pointer, n int, tmpl unsafe.Pointer) { fillCellsNEON(dst, n, tmpl) }
func fillASCII(dst unsafe.Pointer, n int, tmpl unsafe.Pointer, src *byte) {
	fillASCIINEON(dst, n, tmpl, src)
}
func fillASCIIRunes(dst unsafe.Pointer, n int, src *byte) {
	fillASCIIRunesWords(dst, n, src)
}
func zeroCells(dst unsafe.Pointer, n int) { zeroCellsNEON(dst, n) }

//go:noescape
func fillCellsNEON(dst unsafe.Pointer, n int, tmpl unsafe.Pointer)

//go:noescape
func fillASCIINEON(dst unsafe.Pointer, n int, tmpl unsafe.Pointer, src *byte)

//go:noescape
func zeroCellsNEON(dst unsafe.Pointer, n int)
