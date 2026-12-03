package govt

import (
	"unsafe"

	"github.com/mengzhuo/govt/internal/ascii"
)

// scanASCII returns the number of leading printable ASCII bytes in p[:n].
// Assembly-backed kernels live in internal/ascii; this is the package-facing
// adapter used by the parser and benchmarks.
func scanASCII(p *byte, n int) int {
	if n <= 0 {
		return 0
	}
	return ascii.Scan(unsafe.Slice(p, n))
}
