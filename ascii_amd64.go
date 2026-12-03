//go:build amd64 && !purego

package vt

import "github.com/mengzhuo/vt/internal/cpu"

// scanASCII returns the number of leading printable ASCII bytes (0x20..0x7e)
// in p[:n]. It dispatches to AVX2 when available, otherwise SSE2.
func scanASCII(p *byte, n int) int {
	if cpu.HasAVX2 {
		return scanASCIIAVX2(p, n)
	}
	return scanASCIISSE2(p, n)
}

//go:noescape
func scanASCIISSE2(p *byte, n int) int

//go:noescape
func scanASCIIAVX2(p *byte, n int) int
