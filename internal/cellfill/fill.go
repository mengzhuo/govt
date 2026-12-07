package cellfill

import (
	"unsafe"

	"github.com/mengzhuo/govt/internal/cpu"
)

// Fill writes tmpl into n cells of stride bytes. It returns false when the
// caller should use a scalar loop (unsupported size or CPU).
func Fill(dst unsafe.Pointer, n int, stride uintptr, tmpl unsafe.Pointer) bool {
	if n <= 0 || stride != 40 || !haveAVX2 || !cpu.HasAVX2 {
		return false
	}
	fillCellsAVX2(dst, n, tmpl)
	return true
}

// FillASCII writes tmpl into n 40-byte cells and overwrites each cell rune
// with the corresponding source byte. It returns false when unsupported.
func FillASCII(dst unsafe.Pointer, n int, stride uintptr, tmpl unsafe.Pointer, src *byte) bool {
	if n <= 0 || stride != 40 || !haveAVX2 || !cpu.HasAVX2 {
		return false
	}
	fillASCIIAVX2(dst, n, tmpl, src)
	return true
}

// Zero clears n 40-byte cells. It returns false when unsupported.
func Zero(dst unsafe.Pointer, n int, stride uintptr) bool {
	if n <= 0 || stride != 40 || !haveAVX2 || !cpu.HasAVX2 {
		return false
	}
	zeroCellsAVX2(dst, n)
	return true
}
