//go:build amd64 && !purego

package cellfill

import (
	"unsafe"

	"github.com/mengzhuo/govt/internal/cpu"
)

const haveSIMD = true

func cpuOK() bool { return cpu.HasAVX2 }

func fillCells(dst unsafe.Pointer, n int, tmpl unsafe.Pointer) { fillCellsAVX2(dst, n, tmpl) }
func fillASCII(dst unsafe.Pointer, n int, tmpl unsafe.Pointer, src *byte) {
	fillASCIIAVX2(dst, n, tmpl, src)
}
func fillASCIIRunes(dst unsafe.Pointer, n int, src *byte) {
	fillASCIIRunesAVX2(dst, n, src)
}
func zeroCells(dst unsafe.Pointer, n int) { zeroCellsAVX2(dst, n) }

//go:noescape
func fillCellsAVX2(dst unsafe.Pointer, n int, tmpl unsafe.Pointer)

//go:noescape
func fillASCIIAVX2(dst unsafe.Pointer, n int, tmpl unsafe.Pointer, src *byte)

//go:noescape
func fillASCIIRunesAVX2(dst unsafe.Pointer, n int, src *byte)

//go:noescape
func zeroCellsAVX2(dst unsafe.Pointer, n int)
