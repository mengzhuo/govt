//go:build amd64

package cpu

import "testing"

func TestHasAVX2Stable(t *testing.T) {
	if HasAVX2 != hasAVX2() {
		t.Fatal("cached AVX2 detection disagrees with re-detection")
	}
	t.Logf("AVX2=%v", HasAVX2)
}
