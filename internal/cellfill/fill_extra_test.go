//go:build amd64 && !purego

package cellfill

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/mengzhuo/govt/internal/cpu"
)

func TestFillASCIICells(t *testing.T) {
	if !cpu.HasAVX2 {
		t.Skip("AVX2 not available")
	}
	tmpl := [40]byte{}
	for i := range tmpl {
		tmpl[i] = byte(i*7 + 3)
	}
	dst := make([][40]byte, 3)
	src := []byte{'a', 'b', 'c'}
	if !FillASCII(unsafe.Pointer(&dst[0][0]), len(dst), 40, unsafe.Pointer(&tmpl[0]), &src[0]) {
		t.Fatal("FillASCII returned false")
	}
	for i := range dst {
		want := tmpl
		want[24] = src[i]
		want[25], want[26], want[27] = 0, 0, 0
		if !bytes.Equal(dst[i][:], want[:]) {
			t.Fatalf("cell %d = %x, want %x", i, dst[i], want)
		}
	}
}

func TestFillASCIIRunes(t *testing.T) {
	for _, n := range []int{1, 2, 3, 4, 5, 7, 8, 9, 120} {
		dst := make([][40]byte, n)
		src := make([]byte, n)
		for i := range src {
			src[i] = byte('a' + i%26)
		}
		if !FillASCIIRunes(unsafe.Pointer(&dst[0][0]), n, 40, &src[0]) {
			t.Fatalf("n=%d: FillASCIIRunes returned false", n)
		}
		for i := range dst {
			var want [40]byte
			want[24] = src[i]
			if dst[i] != want {
				t.Fatalf("n=%d cell %d = %x, want %x", n, i, dst[i], want)
			}
		}
	}
	var one [40]byte
	if FillASCIIRunes(unsafe.Pointer(&one[0]), 0, 40, &one[0]) {
		t.Fatal("zero count accepted")
	}
	if FillASCIIRunes(unsafe.Pointer(&one[0]), 1, 32, &one[0]) {
		t.Fatal("bad stride accepted")
	}
}

func TestZeroCells(t *testing.T) {
	if !cpu.HasAVX2 {
		t.Skip("AVX2 not available")
	}
	lengths := []int{120, 240}
	for n := 1; n <= 18; n++ {
		lengths = append(lengths, n)
	}
	for _, n := range lengths {
		dst := bytes.Repeat([]byte{0xff}, n*40)
		if !Zero(unsafe.Pointer(&dst[0]), n, 40) {
			t.Fatalf("n=%d: Zero returned false", n)
		}
		for i, b := range dst {
			if b != 0 {
				t.Fatalf("n=%d byte %d not zero: %x", n, i, dst[i:i+1])
			}
		}
	}
}
