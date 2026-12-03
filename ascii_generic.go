//go:build (!amd64 && !riscv64 && !arm64) || ((amd64 || arm64) && purego)

package vt

import "unsafe"

// scanASCII returns the number of leading printable ASCII bytes (0x20..0x7e)
// in p[:n].
func scanASCII(p *byte, n int) int {
	b := unsafe.Slice(p, n)
	i := 0
	for i < n && b[i] >= 0x20 && b[i] <= 0x7e {
		i++
	}
	return i
}
