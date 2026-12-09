package govt

import "testing"

func TestSetPaletteColorTouchesRevision(t *testing.T) {
	term := New(Options{Cols: 4, Rows: 2})
	rev := term.Revision()
	term.SetPaletteColor(1, RGBColor(1, 2, 3))
	if term.Revision() == rev {
		t.Fatal("palette change did not update revision")
	}
}
