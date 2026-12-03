//go:build amd64 && !purego

package vt

import (
	"bytes"
	"testing"

	"github.com/mengzhuo/vt/internal/cpu"
)

func refScan(b []byte) int {
	i := 0
	for i < len(b) && b[i] >= 0x20 && b[i] <= 0x7e {
		i++
	}
	return i
}

func TestASCIIKernels(t *testing.T) {
	for n := 0; n < 100; n++ {
		data := bytes.Repeat([]byte("abc"), n/3+1)[:n]
		if n > 0 && n%5 == 0 {
			data[n-1] = 0x1b
		}
		want := refScan(data)
		got := 0
		if n > 0 {
			got = scanASCIISSE2(&data[0], n)
		}
		if got != want {
			t.Fatalf("sse n=%d got %d want %d", n, got, want)
		}
		if !cpu.HasAVX2 {
			continue
		}
		got = 0
		if n > 0 {
			got = scanASCIIAVX2(&data[0], n)
		}
		if got != want {
			t.Fatalf("avx n=%d got %d want %d", n, got, want)
		}
	}
}

func BenchmarkScanASCIISSE2(b *testing.B) {
	data := bytes.Repeat([]byte("abcdefghijklmnopqrstuvwxyz0123456789"), 4096)
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scanASCIISSE2(&data[0], len(data))
	}
}

func BenchmarkScanASCIIAVX2(b *testing.B) {
	if !cpu.HasAVX2 {
		b.Skip("avx2 unavailable")
	}
	data := bytes.Repeat([]byte("abcdefghijklmnopqrstuvwxyz0123456789"), 4096)
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scanASCIIAVX2(&data[0], len(data))
	}
}
func TestScanASCIIFallback(t *testing.T) {
	if !cpu.HasAVX2 {
		t.Skip("already using fallback")
	}
	old := cpu.HasAVX2
	cpu.HasAVX2 = false
	defer func() { cpu.HasAVX2 = old }()

	data := bytes.Repeat([]byte("abc"), 40)
	if got := scanASCII(&data[0], len(data)); got != len(data) {
		t.Fatalf("fallback scan = %d", got)
	}
	data[19] = 0x1b
	if got := scanASCII(&data[0], len(data)); got != 19 {
		t.Fatalf("fallback stop = %d", got)
	}
}
