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
	tmpl := [56]byte{}
	for i := range tmpl {
		tmpl[i] = byte(i*7 + 3)
	}
	dst := make([][56]byte, 3)
	src := []byte{'a', 'b', 'c'}
	if !FillASCII(unsafe.Pointer(&dst[0][0]), len(dst), 56, unsafe.Pointer(&tmpl[0]), &src[0]) {
		t.Fatal("FillASCII returned false")
	}
	for i := range dst {
		want := tmpl
		want[0] = src[i]
		want[1], want[2], want[3] = 0, 0, 0
		if !bytes.Equal(dst[i][:], want[:]) {
			t.Fatalf("cell %d = %x, want %x", i, dst[i], want)
		}
	}
}

func TestZeroCells(t *testing.T) {
	if !cpu.HasAVX2 {
		t.Skip("AVX2 not available")
	}
	dst := make([][56]byte, 4)
	for i := range dst {
		for j := range dst[i] {
			dst[i][j] = 0xff
		}
	}
	if !Zero(unsafe.Pointer(&dst[0][0]), len(dst), 56) {
		t.Fatal("Zero returned false")
	}
	for i := range dst {
		for _, b := range dst[i] {
			if b != 0 {
				t.Fatalf("cell %d not zero: %x", i, dst[i])
			}
		}
	}
}
