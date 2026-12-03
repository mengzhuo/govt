//go:build riscv64

package vt

import "unsafe"

// scanASCII uses an 8-byte word-at-a-time scan on riscv64.
func scanASCII(p *byte, n int) int {
	return scanASCIIWords(unsafe.Slice(p, n))
}
