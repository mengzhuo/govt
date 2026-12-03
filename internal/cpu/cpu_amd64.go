//go:build amd64

package cpu

// HasAVX2 reports whether the CPU supports AVX2 and the OS has enabled the
// AVX register state.
var HasAVX2 = hasAVX2()

//go:noescape
func hasAVX2() bool
