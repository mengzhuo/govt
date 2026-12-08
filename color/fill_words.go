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
	for i+8 <= n {
		p := unsafe.Pointer(&dst[i])
		*(*uint64)(p) = v
		*(*uint64)(unsafe.Add(p, 8)) = v
		*(*uint64)(unsafe.Add(p, 16)) = v
		*(*uint64)(unsafe.Add(p, 24)) = v
		i += 8
	}
	for i+2 <= n {
		*(*uint64)(unsafe.Pointer(&dst[i])) = v
		i += 2
	}
	for i < n {
		dst[i] = c
		i++
	}
}
