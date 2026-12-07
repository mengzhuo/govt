//go:build amd64 && !purego

package cellfill

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/mengzhuo/govt/internal/cpu"
)

func TestFillCells(t *testing.T) {
	if !cpu.HasAVX2 {
		t.Skip("AVX2 not available")
	}
	tmpl := [40]byte{}
	for i := range tmpl {
		tmpl[i] = byte(i*7 + 3)
	}
	dst := make([][40]byte, 17)
	if !Fill(unsafe.Pointer(&dst[0][0]), len(dst), 40, unsafe.Pointer(&tmpl[0])) {
		t.Fatal("Fill returned false")
	}
	for i := range dst {
		if !bytes.Equal(dst[i][:], tmpl[:]) {
			t.Fatalf("cell %d = %x, want %x", i, dst[i], tmpl)
		}
	}
}

func TestFillRejects(t *testing.T) {
	var b [40]byte
	if Fill(unsafe.Pointer(&b[0]), 0, 40, unsafe.Pointer(&b[0])) {
		t.Fatal("zero count accepted")
	}
	if Fill(unsafe.Pointer(&b[0]), 1, 32, unsafe.Pointer(&b[0])) {
		t.Fatal("bad stride accepted")
	}
}
