package cellfill

import "unsafe"

// 40-byte cells are five 64-bit words. The word path is used on pure-Go
// builds and on architectures without a hand-written kernel (riscv64).
func fillCellsWords(dst unsafe.Pointer, n int, tmpl unsafe.Pointer) {
	t := *(*[5]uint64)(tmpl)
	for i := 0; i < n; i++ {
		p := unsafe.Add(dst, uintptr(i)*40)
		*(*[5]uint64)(p) = t
	}
}

func fillASCIIWords(dst unsafe.Pointer, n int, tmpl unsafe.Pointer, src *byte) {
	t := *(*[5]uint64)(tmpl)
	sp := unsafe.Slice(src, n)
	for i := 0; i < n; i++ {
		p := unsafe.Add(dst, uintptr(i)*40)
		*(*[5]uint64)(p) = t
		*(*uint32)(unsafe.Add(p, 24)) = uint32(sp[i])
	}
}

func fillASCIIRunesWords(dst unsafe.Pointer, n int, src *byte) {
	sp := unsafe.Slice(src, n)
	for i := range n {
		*(*uint32)(unsafe.Add(dst, uintptr(i)*40+24)) = uint32(sp[i])
	}
}

func zeroCellsWords(dst unsafe.Pointer, n int) {
	var zero [5]uint64
	for i := 0; i < n; i++ {
		p := unsafe.Add(dst, uintptr(i)*40)
		*(*[5]uint64)(p) = zero
	}
}
