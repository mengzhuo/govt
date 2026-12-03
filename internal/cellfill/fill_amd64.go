//go:build amd64 && !purego

package cellfill

import "unsafe"

const haveAVX2 = true

//go:noescape
func fillCellsAVX2(dst unsafe.Pointer, n int, tmpl unsafe.Pointer)
