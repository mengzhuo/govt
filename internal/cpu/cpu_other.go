//go:build !amd64

package cpu

// HasAVX2 is false on non-amd64 architectures.
var HasAVX2 = false
