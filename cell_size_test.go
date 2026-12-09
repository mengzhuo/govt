package govt

import (
	"testing"
	"unsafe"
)

func TestCellSize(t *testing.T) {
	if got := unsafe.Sizeof(Cell{}); got != 40 {
		t.Fatalf("Cell size = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Cell{}.Combining); got != 0 {
		t.Fatalf("Combining offset = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Cell{}.Style); got != 8 {
		t.Fatalf("Style offset = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Cell{}.Rune); got != 24 {
		t.Fatalf("Rune offset = %d, want 24", got)
	}
}
