package govt

import "testing"

func TestPaletteSingletonAndCOW(t *testing.T) {
	a := New(Options{Cols: 4, Rows: 2})
	b := New(Options{Cols: 4, Rows: 2})
	if a.PaletteRef() != b.PaletteRef() {
		t.Fatal("default palette is not shared")
	}
	old := a.PaletteRef()
	a.SetPaletteColor(1, RGBColor(9, 8, 7))
	if a.PaletteRef() == old {
		t.Fatal("palette mutation did not copy")
	}
	if old[1] == a.PaletteColor(1) {
		t.Fatal("old snapshot changed")
	}
	if b.PaletteRef() != old {
		t.Fatal("other terminal palette changed")
	}
}
