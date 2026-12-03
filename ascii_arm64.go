//go:build arm64 && !purego && !goexperiment.simd

package vt

// scanASCII uses NEON on arm64.
func scanASCII(p *byte, n int) int {
	return scanASCIINEON(p, n)
}

//go:noescape
func scanASCIINEON(p *byte, n int) int
