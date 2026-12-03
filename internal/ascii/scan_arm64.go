//go:build arm64 && !purego && !goexperiment.simd

package ascii

func scan(b []byte) int {
	return scanASCIINEON(&b[0], len(b))
}

//go:noescape
func scanASCIINEON(p *byte, n int) int
