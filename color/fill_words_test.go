package color

import (
	"reflect"
	"testing"
)

func TestFillWords(t *testing.T) {
	c := RGBA{R: 1, G: 2, B: 3, A: 4}
	for n := 0; n < 70; n++ {
		for off := 0; off < 8; off++ {
			buf := make([]RGBA, n+off+2)
			for i := range buf {
				buf[i] = RGBA{R: 9, G: 9, B: 9, A: 9}
			}
			slice := buf[off : off+n]
			fillWords(slice, c)
			for i := range slice {
				if slice[i] != c {
					t.Fatalf("n=%d off=%d i=%d got %+v", n, off, i, slice[i])
				}
			}
			if off > 0 && buf[off-1] != (RGBA{9, 9, 9, 9}) {
				t.Fatalf("n=%d off=%d prefix overwritten", n, off)
			}
			if off+n < len(buf) && buf[off+n] != (RGBA{9, 9, 9, 9}) {
				t.Fatalf("n=%d off=%d suffix overwritten", n, off)
			}
		}
	}

	want := make([]RGBA, 50)
	fillScalar(want, c)
	got := make([]RGBA, 50)
	fillWords(got, c)
	if !reflect.DeepEqual(got, want) {
		t.Fatal("word fill differs from scalar")
	}
}
