//go:build !(linux && arm64)

package cpu

// HasSVE is false when SVE detection is not implemented for the target.
var HasSVE = false
