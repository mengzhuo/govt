package cellfill

import "unsafe"

// Fill writes tmpl into n cells of stride bytes. It returns false when the
// caller should use a scalar loop (unsupported size).
func Fill(dst unsafe.Pointer, n int, stride uintptr, tmpl unsafe.Pointer) bool {
	if n <= 0 || stride != 40 {
		return false
	}
	if haveSIMD && cpuOK() {
		fillCells(dst, n, tmpl)
	} else {
		fillCellsWords(dst, n, tmpl)
	}
	return true
}

// FillASCII writes tmpl into n 40-byte cells and overwrites each cell rune
// with the corresponding source byte.
func FillASCII(dst unsafe.Pointer, n int, stride uintptr, tmpl unsafe.Pointer, src *byte) bool {
	if n <= 0 || stride != 40 {
		return false
	}
	if haveSIMD && cpuOK() {
		fillASCII(dst, n, tmpl, src)
	} else {
		fillASCIIWords(dst, n, tmpl, src)
	}
	return true
}

// Zero clears n 40-byte cells.
func Zero(dst unsafe.Pointer, n int, stride uintptr) bool {
	if n <= 0 || stride != 40 {
		return false
	}
	if haveSIMD && cpuOK() {
		zeroCells(dst, n)
	} else {
		zeroCellsWords(dst, n)
	}
	return true
}
