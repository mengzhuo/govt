package cellfill

import (
	"strconv"
	"testing"
	"unsafe"
)

var benchSink byte

func benchTemplate() [40]byte {
	var tmpl [40]byte
	for i := range tmpl {
		tmpl[i] = byte(i*7 + 3)
	}
	return tmpl
}

func BenchmarkFill(b *testing.B) {
	tmpl := benchTemplate()
	for _, n := range []int{1, 8, 24, 120, 240} {
		b.Run("n="+strconv.Itoa(n), func(b *testing.B) {
			cells := make([]byte, n*40)
			b.SetBytes(int64(len(cells)))
			b.ReportAllocs()
			for b.Loop() {
				Fill(unsafe.Pointer(&cells[0]), n, 40, unsafe.Pointer(&tmpl[0]))
			}
			benchSink ^= cells[0]
		})
	}
}

func BenchmarkFillASCII(b *testing.B) {
	tmpl := benchTemplate()
	for _, n := range []int{1, 8, 24, 120, 240} {
		b.Run("n="+strconv.Itoa(n), func(b *testing.B) {
			cells := make([]byte, n*40)
			src := make([]byte, n)
			for i := range src {
				src[i] = byte('a' + i%26)
			}
			b.SetBytes(int64(len(cells)))
			b.ReportAllocs()
			for b.Loop() {
				FillASCII(unsafe.Pointer(&cells[0]), n, 40, unsafe.Pointer(&tmpl[0]), &src[0])
			}
			benchSink ^= cells[0]
		})
	}
}

func BenchmarkFillASCIIRunes(b *testing.B) {
	for _, n := range []int{1, 8, 24, 120, 240} {
		b.Run("n="+strconv.Itoa(n), func(b *testing.B) {
			cells := make([]byte, n*40)
			src := make([]byte, n)
			for i := range src {
				src[i] = byte('a' + i%26)
			}
			b.SetBytes(int64(len(cells)))
			b.ReportAllocs()
			for b.Loop() {
				FillASCIIRunes(unsafe.Pointer(&cells[0]), n, 40, &src[0])
			}
			benchSink ^= cells[0]
		})
	}
}

func BenchmarkZero(b *testing.B) {
	for _, n := range []int{1, 8, 24, 120, 240} {
		b.Run("n="+strconv.Itoa(n), func(b *testing.B) {
			cells := make([]byte, n*40)
			b.SetBytes(int64(len(cells)))
			b.ReportAllocs()
			for b.Loop() {
				Zero(unsafe.Pointer(&cells[0]), n, 40)
			}
			benchSink ^= cells[0]
		})
	}
}
