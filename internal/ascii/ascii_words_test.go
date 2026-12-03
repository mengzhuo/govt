package ascii

import (
	"bytes"
	"math/rand"
	"testing"
)

func refScanASCII(b []byte) int {
	i := 0
	for i < len(b) && b[i] >= 0x20 && b[i] <= 0x7e {
		i++
	}
	return i
}

func TestASCIIWordAllPrintable(t *testing.T) {
	for v := 0; v < 256; v++ {
		x := uint64(v) * 0x0101010101010101
		got := asciiWordAllPrintable(x)
		want := v >= 0x20 && v <= 0x7e
		if got != want {
			t.Fatalf("byte %#x: got %v want %v", v, got, want)
		}
	}
	// Every all-printable word must be accepted; any non-printable byte must
	// reject the word.
	for v := 0; v < 256; v++ {
		for pos := 0; pos < 8; pos++ {
			x := uint64(0x41) * 0x0101010101010101
			x &^= uint64(0xff) << (8 * pos)
			x |= uint64(v) << (8 * pos)
			got := asciiWordAllPrintable(x)
			want := v >= 0x20 && v <= 0x7e
			if got != want {
				t.Fatalf("byte %#x pos %d: got %v want %v", v, pos, got, want)
			}
		}
	}
}

func TestScanASCIIWords(t *testing.T) {
	for n := 0; n < 130; n++ {
		b := bytes.Repeat([]byte("a"), n)
		if n > 0 && n%11 == 0 {
			b[n-1] = 0x1b
		}
		if got, want := scanASCIIWords(b), refScanASCII(b); got != want {
			t.Fatalf("n=%d got %d want %d", n, got, want)
		}
	}

	rng := rand.New(rand.NewSource(11))
	for i := 0; i < 20000; i++ {
		n := rng.Intn(200)
		b := make([]byte, n)
		for j := range b {
			b[j] = byte(rng.Intn(256))
		}
		if got, want := scanASCIIWords(b), refScanASCII(b); got != want {
			t.Fatalf("random n=%d got %d want %d", n, got, want)
		}
	}

	// Force unaligned slices.
	buf := bytes.Repeat([]byte("x"), 1024)
	for off := 1; off < 8; off++ {
		if got := scanASCIIWords(buf[off:]); got != len(buf)-off {
			t.Fatalf("offset %d = %d", off, got)
		}
	}
}
