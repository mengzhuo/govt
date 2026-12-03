// Package cellfill fills fixed 56-byte cells with a template using AVX2 when
// available. It has no dependency on the terminal package.
package cellfill

import (
	"unsafe"

	"github.com/mengzhuo/govt/internal/cpu"
)

// Fill writes tmpl into n cells of stride bytes. It returns false when the
// caller should use a scalar loop (unsupported size or CPU).
func Fill(dst unsafe.Pointer, n int, stride uintptr, tmpl unsafe.Pointer) bool {
	if n <= 0 || stride != 56 || !haveAVX2 || !cpu.HasAVX2 {
		return false
	}
	fillCellsAVX2(dst, n, tmpl)
	return true
}
