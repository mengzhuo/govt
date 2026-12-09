//go:build arm64 && !purego

package cellfill

import (
	"bytes"
	"testing"
	"unsafe"
)

func TestFillCellsNEON(t *testing.T) {
	var tmpl [40]byte
	for i := range tmpl {
		tmpl[i] = byte(i*7 + 3)
	}
	dst := make([][40]byte, 5)
	if !Fill(unsafe.Pointer(&dst[0][0]), len(dst), 40, unsafe.Pointer(&tmpl[0])) {
		t.Fatal("Fill returned false")
	}
	for i := range dst {
		if !bytes.Equal(dst[i][:], tmpl[:]) {
			t.Fatalf("cell %d = %x", i, dst[i])
		}
	}
	src := []byte{'a', 'b', 'c', 'd', 'e'}
	if !FillASCII(unsafe.Pointer(&dst[0][0]), len(dst), 40, unsafe.Pointer(&tmpl[0]), &src[0]) {
		t.Fatal("FillASCII returned false")
	}
	for i := range dst {
		want := tmpl
		want[24], want[25], want[26], want[27] = src[i], 0, 0, 0
		if !bytes.Equal(dst[i][:], want[:]) {
			t.Fatalf("ascii cell %d = %x", i, dst[i])
		}
	}
	if !Zero(unsafe.Pointer(&dst[0][0]), len(dst), 40) {
		t.Fatal("Zero returned false")
	}
	for i := range dst {
		for _, b := range dst[i] {
			if b != 0 {
				t.Fatalf("zero cell %d = %x", i, dst[i])
			}
		}
	}
}
