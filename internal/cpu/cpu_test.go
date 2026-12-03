package cpu

import "testing"

func TestHasAVX2Value(t *testing.T) {
	t.Logf("AVX2=%v SVE=%v", HasAVX2, HasSVE)
}
