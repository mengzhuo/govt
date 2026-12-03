//go:build amd64 && !purego

package ascii

import "github.com/mengzhuo/govt/internal/cpu"

func scan(b []byte) int {
	if cpu.HasAVX2 {
		return scanASCIIAVX2(&b[0], len(b))
	}
	return scanASCIISSE2(&b[0], len(b))
}

//go:noescape
func scanASCIISSE2(p *byte, n int) int

//go:noescape
func scanASCIIAVX2(p *byte, n int) int
