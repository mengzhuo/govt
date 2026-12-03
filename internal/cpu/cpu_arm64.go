//go:build linux && arm64

package cpu

import "syscall"

const (
	prSVEGetVL = 51
	prSVESetVL = 50
)

// HasSVE reports whether the kernel exposes SVE and a vector length can be
// established.
var HasSVE = hasSVE()

func hasSVE() bool {
	r, _, errno := syscall.Syscall6(syscall.SYS_PRCTL, prSVEGetVL, 0, 0, 0, 0, 0)
	if errno != 0 {
		return false
	}
	// Prefer a wider vector to amortize per-chunk predicate setup. The kernel
	// returns the actual length, which may be smaller.
	if v, _, e := syscall.Syscall6(syscall.SYS_PRCTL, prSVESetVL, 256, 0, 0, 0, 0); e == 0 && v > 0 {
		r = v
	}
	return r > 0
}
