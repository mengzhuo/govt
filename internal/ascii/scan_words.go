package ascii

import "unsafe"

const (
	asciiLo   = 0x2020202020202020
	asciiOnes = 0x0101010101010101
	asciiHigh = 0x8080808080808080
)

// asciiWordAllPrintable reports whether all eight bytes of x are printable
// ASCII (0x20..0x7e). It uses SWAR so the check is branch-free per byte.
func asciiWordAllPrintable(x uint64) bool {
	less := (x - asciiLo) &^ x & asciiHigh
	more := ((x + asciiOnes) | x) & asciiHigh
	return less|more == 0
}

// scanASCIIWords is the word-at-a-time implementation used on riscv64. It
// scans eight bytes per iteration once the slice is 8-byte aligned.
func scanASCIIWords(b []byte) int {
	n := len(b)
	i := 0
	for i < n && uintptr(unsafe.Pointer(&b[i]))&7 != 0 {
		if b[i] < 0x20 || b[i] > 0x7e {
			return i
		}
		i++
	}
	for i+32 <= n {
		p := unsafe.Pointer(&b[i])
		x0 := *(*uint64)(p)
		x1 := *(*uint64)(unsafe.Add(p, 8))
		x2 := *(*uint64)(unsafe.Add(p, 16))
		x3 := *(*uint64)(unsafe.Add(p, 24))
		if !asciiWordAllPrintable(x0) || !asciiWordAllPrintable(x1) ||
			!asciiWordAllPrintable(x2) || !asciiWordAllPrintable(x3) {
			break
		}
		i += 32
	}
	for i+8 <= n {
		x := *(*uint64)(unsafe.Pointer(&b[i]))
		if !asciiWordAllPrintable(x) {
			break
		}
		i += 8
	}
	for i < n && b[i] >= 0x20 && b[i] <= 0x7e {
		i++
	}
	return i
}
