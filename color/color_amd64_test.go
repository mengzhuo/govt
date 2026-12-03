//go:build amd64 && !purego

package color

import (
	"math/rand"
	"reflect"
	"testing"

	"github.com/mengzhuo/govt/internal/cpu"
)

func TestColorKernels(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	c := RGBA{R: 10, G: 20, B: 30, A: 77}

	fillSSE := make([]RGBA, 32)
	fillRGBA(&fillSSE[0], len(fillSSE), RGBA{R: 1, G: 2, B: 3, A: 4}.Packed())
	for i := range fillSSE {
		if fillSSE[i] != (RGBA{1, 2, 3, 4}) {
			t.Fatalf("sse fill[%d] = %+v", i, fillSSE[i])
		}
	}

	blendSSE := make([]RGBA, 32)
	wantSSE := make([]RGBA, 32)
	for i := range blendSSE {
		blendSSE[i] = RGBA{uint8(rng.Intn(256)), uint8(rng.Intn(256)), uint8(rng.Intn(256)), uint8(rng.Intn(256))}
		wantSSE[i] = blendSSE[i]
	}
	srcPacked := uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16 | 0xff000000
	blendOverRGBA(&blendSSE[0], len(blendSSE), srcPacked, uint32(c.A))
	blendScalar(wantSSE, c)
	if !reflect.DeepEqual(blendSSE, wantSSE) {
		t.Fatal("sse blend mismatch")
	}

	if !cpu.HasAVX2 {
		return
	}
	fillAVX := make([]RGBA, 32)
	fillRGBA_AVX2(&fillAVX[0], len(fillAVX), RGBA{R: 1, G: 2, B: 3, A: 4}.Packed())
	if !reflect.DeepEqual(fillAVX, fillSSE) {
		t.Fatal("avx fill mismatch")
	}

	blendAVX := make([]RGBA, 32)
	wantAVX := make([]RGBA, 32)
	for i := range blendAVX {
		blendAVX[i] = RGBA{uint8(rng.Intn(256)), uint8(rng.Intn(256)), uint8(rng.Intn(256)), uint8(rng.Intn(256))}
		wantAVX[i] = blendAVX[i]
	}
	blendOverRGBA_AVX2(&blendAVX[0], len(blendAVX), srcPacked, uint32(c.A))
	blendScalar(wantAVX, c)
	if !reflect.DeepEqual(blendAVX, wantAVX) {
		t.Fatal("avx blend mismatch")
	}
}

func BenchmarkFillSSE2(b *testing.B) {
	buf := make([]RGBA, 1<<16)
	c := RGBA{R: 1, G: 2, B: 3, A: 255}.Packed()
	b.SetBytes(int64(len(buf) * 4))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fillRGBA(&buf[0], len(buf), c)
	}
}

func BenchmarkFillAVX2(b *testing.B) {
	if !cpu.HasAVX2 {
		b.Skip("avx2 unavailable")
	}
	buf := make([]RGBA, 1<<16)
	c := RGBA{R: 1, G: 2, B: 3, A: 255}.Packed()
	b.SetBytes(int64(len(buf) * 4))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fillRGBA_AVX2(&buf[0], len(buf), c)
	}
}

func BenchmarkBlendSSE2(b *testing.B) {
	buf := make([]RGBA, 1<<16)
	for i := range buf {
		buf[i] = RGBA{R: uint8(i), G: 1, B: 2, A: 255}
	}
	c := RGBA{R: 200, G: 100, B: 50, A: 128}
	srcPacked := c.Packed() | 0xff000000
	b.SetBytes(int64(len(buf) * 4))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		blendOverRGBA(&buf[0], len(buf), srcPacked, uint32(c.A))
	}
}

func BenchmarkBlendAVX2(b *testing.B) {
	if !cpu.HasAVX2 {
		b.Skip("avx2 unavailable")
	}
	buf := make([]RGBA, 1<<16)
	for i := range buf {
		buf[i] = RGBA{R: uint8(i), G: 1, B: 2, A: 255}
	}
	c := RGBA{R: 200, G: 100, B: 50, A: 128}
	srcPacked := c.Packed() | 0xff000000
	b.SetBytes(int64(len(buf) * 4))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		blendOverRGBA_AVX2(&buf[0], len(buf), srcPacked, uint32(c.A))
	}
}
func TestDispatchFallback(t *testing.T) {
	if !cpu.HasAVX2 {
		t.Skip("already using fallback")
	}
	old := cpu.HasAVX2
	cpu.HasAVX2 = false
	defer func() { cpu.HasAVX2 = old }()

	rng := rand.New(rand.NewSource(9))
	for n := 0; n < 40; n++ {
		if n == 0 {
			continue
		}
		dst := make([]RGBA, n)
		for i := range dst {
			dst[i] = RGBA{uint8(rng.Intn(256)), uint8(rng.Intn(256)), uint8(rng.Intn(256)), uint8(rng.Intn(256))}
		}
		scalar := append([]RGBA(nil), dst...)
		c := RGBA{R: 5, G: 6, B: 7, A: 133}
		BlendOver(dst, c)
		blendScalar(scalar, c)
		if !reflect.DeepEqual(dst, scalar) {
			t.Fatalf("fallback n=%d mismatch", n)
		}
		fill := make([]RGBA, n)
		Fill(fill, RGBA{R: 1, G: 2, B: 3, A: 4})
		for i := range fill {
			if fill[i] != (RGBA{1, 2, 3, 4}) {
				t.Fatalf("fallback fill n=%d", n)
			}
		}
	}
}
