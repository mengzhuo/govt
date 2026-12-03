//go:build arm64 && !purego && goexperiment.simd

package ascii

import "github.com/mengzhuo/govt/internal/cpu"

func scan(b []byte) int {
	if cpu.HasSVE {
		return scanASCIISVE(&b[0], len(b))
	}
	return scanASCIINEON(&b[0], len(b))
}

//go:noescape
func scanASCIINEON(p *byte, n int) int

//go:noescape
func scanASCIISVE(p *byte, n int) int
