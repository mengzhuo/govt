//go:build !amd64 || purego

package cellfill

import "unsafe"

const haveAVX2 = false

func fillCellsAVX2(dst unsafe.Pointer, n int, tmpl unsafe.Pointer) {}
