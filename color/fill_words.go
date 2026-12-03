package color

import "unsafe"

// fillWords fills two pixels per 64-bit store once dst is 8-byte aligned.
func fillWords(dst []RGBA, c RGBA) {
	n := len(dst)
	i := 0
	for i < n && uintptr(unsafe.Pointer(&dst[i]))&7 != 0 {
		dst[i] = c
		i++
	}
	v := uint64(c.Packed()) | uint64(c.Packed())<<32
	for i+2 <= n {
		*(*uint64)(unsafe.Pointer(&dst[i])) = v
		i += 2
	}
	for i < n {
		dst[i] = c
		i++
	}
}
