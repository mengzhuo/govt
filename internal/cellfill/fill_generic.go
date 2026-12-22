//go:build (!amd64 && !arm64) || purego

package cellfill

import "unsafe"

const haveSIMD = false

func cpuOK() bool { return true }

func fillCells(dst unsafe.Pointer, n int, tmpl unsafe.Pointer)            {}
func fillASCII(dst unsafe.Pointer, n int, tmpl unsafe.Pointer, src *byte) {}
func fillASCIIRunes(dst unsafe.Pointer, n int, src *byte) {
	fillASCIIRunesWords(dst, n, src)
}
func zeroCells(dst unsafe.Pointer, n int) {}
