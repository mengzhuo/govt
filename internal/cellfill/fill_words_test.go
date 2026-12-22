package cellfill

import (
	"bytes"
	"testing"
	"unsafe"
)

func TestWordASCIIRunes(t *testing.T) {
	const n = 7
	var dst [n][40]byte
	src := []byte("abcdefg")
	fillASCIIRunesWords(unsafe.Pointer(&dst[0][0]), n, &src[0])
	for i := range dst {
		var want [40]byte
		want[24] = src[i]
		if !bytes.Equal(dst[i][:], want[:]) {
			t.Fatalf("cell %d = %x, want %x", i, dst[i], want)
		}
	}
}

func TestWordFill(t *testing.T) {
	var tmpl [40]byte
	for i := range tmpl {
		tmpl[i] = byte(i*7 + 3)
	}
	dst := make([][40]byte, 3)
	fillCellsWords(unsafe.Pointer(&dst[0][0]), len(dst), unsafe.Pointer(&tmpl[0]))
	for i := range dst {
		if !bytes.Equal(dst[i][:], tmpl[:]) {
			t.Fatalf("cell %d = %x", i, dst[i])
		}
	}
	src := []byte{'a', 'b', 'c'}
	fillASCIIWords(unsafe.Pointer(&dst[0][0]), len(dst), unsafe.Pointer(&tmpl[0]), &src[0])
	for i := range dst {
		want := tmpl
		want[24], want[25], want[26], want[27] = src[i], 0, 0, 0
		if !bytes.Equal(dst[i][:], want[:]) {
			t.Fatalf("ascii cell %d = %x", i, dst[i])
		}
	}
	for i := range dst {
		for j := range dst[i] {
			dst[i][j] = 0xff
		}
	}
	zeroCellsWords(unsafe.Pointer(&dst[0][0]), len(dst))
	for i := range dst {
		for _, b := range dst[i] {
			if b != 0 {
				t.Fatalf("zero cell %d = %x", i, dst[i])
			}
		}
	}
}
