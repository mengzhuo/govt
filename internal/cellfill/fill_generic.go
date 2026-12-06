//go:build !amd64 || purego

package cellfill

import "unsafe"

const haveAVX2 = false

func fillCellsAVX2(dst unsafe.Pointer, n int, tmpl unsafe.Pointer) {}

func fillASCIIAVX2(dst unsafe.Pointer, n int, tmpl unsafe.Pointer, src *byte) {}

func zeroCellsAVX2(dst unsafe.Pointer, n int) {}
