package govt

import (
	"testing"
	"unsafe"
)

func TestCellSize(t *testing.T) {
	if got := unsafe.Sizeof(Cell{}); got != 40 {
		t.Fatalf("Cell size = %d, want 40", got)
	}
}
