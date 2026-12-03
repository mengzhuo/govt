//go:build arm64 && !purego && goexperiment.simd

package vt

import "github.com/mengzhuo/vt/internal/cpu"

// scanASCII uses SVE when available, otherwise NEON.
func scanASCII(p *byte, n int) int {
	if cpu.HasSVE {
		return scanASCIISVE(p, n)
	}
	return scanASCIINEON(p, n)
}

//go:noescape
func scanASCIINEON(p *byte, n int) int

//go:noescape
func scanASCIISVE(p *byte, n int) int
