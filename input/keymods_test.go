package input

import "testing"

func rm(shift, ctrl, alt, super bool) RemapMods {
	return RemapMods{Shift: shift, Ctrl: ctrl, Alt: alt, Super: super}
}

func TestGhosttyRemapUnsided(t *testing.T) {
	var set RemapSet
	if err := set.Parse("ctrl=super"); err != nil {
		t.Fatal(err)
	}
	set.Finalize()
	left := rm(false, true, false, false)
	left.Sides.Ctrl = SideLeft
	right := left
	right.Sides.Ctrl = SideRight
	want := rm(false, false, false, true)
	want.Sides.Super = SideLeft
	if got := set.Apply(left); got != want {
		t.Fatalf("left = %+v", got)
	}
	if got := set.Apply(right); got != want {
		t.Fatalf("right = %+v", got)
	}
}

func TestGhosttyRemapSidedFrom(t *testing.T) {
	var set RemapSet
	if err := set.Parse("left_alt=ctrl"); err != nil {
		t.Fatal(err)
	}
	set.Finalize()
	leftAlt := rm(false, false, true, false)
	leftAlt.Sides.Alt = SideLeft
	want := rm(false, true, false, false)
	want.Sides.Ctrl = SideLeft
	if got := set.Apply(leftAlt); got != want {
		t.Fatalf("left = %+v", got)
	}
	rightAlt := leftAlt
	rightAlt.Sides.Alt = SideRight
	if got := set.Apply(rightAlt); got != rightAlt {
		t.Fatalf("right = %+v", got)
	}
}

func TestGhosttyRemapSidedTo(t *testing.T) {
	var set RemapSet
	if err := set.Parse("ctrl=right_super"); err != nil {
		t.Fatal(err)
	}
	set.Finalize()
	ctrl := rm(false, true, false, false)
	ctrl.Sides.Ctrl = SideLeft
	want := rm(false, false, false, true)
	want.Sides.Super = SideRight
	if got := set.Apply(ctrl); got != want {
		t.Fatalf("to right = %+v", got)
	}
}

func TestGhosttyRemapBothSides(t *testing.T) {
	var set RemapSet
	if err := set.Parse("left_shift=right_ctrl"); err != nil {
		t.Fatal(err)
	}
	set.Finalize()
	shift := rm(true, false, false, false)
	shift.Sides.Shift = SideLeft
	want := rm(false, true, false, false)
	want.Sides.Ctrl = SideRight
	if got := set.Apply(shift); got != want {
		t.Fatalf("both = %+v", got)
	}
}

func TestGhosttyRemapAccumulate(t *testing.T) {
	var set RemapSet
	if err := set.Parse("left_ctrl=super"); err != nil {
		t.Fatal(err)
	}
	if err := set.Parse("left_alt=ctrl"); err != nil {
		t.Fatal(err)
	}
	set.Finalize()
	ctrl := rm(false, true, false, false)
	ctrl.Sides.Ctrl = SideLeft
	super := rm(false, false, false, true)
	super.Sides.Super = SideLeft
	if got := set.Apply(ctrl); got != super {
		t.Fatalf("ctrl = %+v", got)
	}
	alt := rm(false, false, true, false)
	alt.Sides.Alt = SideLeft
	wantCtrl := rm(false, true, false, false)
	wantCtrl.Sides.Ctrl = SideLeft
	if got := set.Apply(alt); got != wantCtrl {
		t.Fatalf("alt = %+v", got)
	}
}

func TestGhosttyRemapErrors(t *testing.T) {
	var set RemapSet
	for _, s := range []string{"ctrl", ""} {
		if err := set.Parse(s); err != ErrMissingAssignment {
			t.Fatalf("parse %q = %v", s, err)
		}
	}
	for _, s := range []string{"invalid=ctrl", "ctrl=invalid", "middle_ctrl=super"} {
		if err := set.Parse(s); err != ErrInvalidMod {
			t.Fatalf("parse %q = %v", s, err)
		}
	}
}

func TestGhosttyRemapIsRemapped(t *testing.T) {
	var set RemapSet
	_ = set.Parse("ctrl=super")
	set.Finalize()
	if !set.IsRemapped(rm(false, true, false, false)) {
		t.Fatal("ctrl")
	}
	if set.IsRemapped(rm(false, false, true, false)) || set.IsRemapped(rm(true, false, false, false)) {
		t.Fatal("other")
	}
}

func TestGhosttyRemapCloneEqual(t *testing.T) {
	var set RemapSet
	_ = set.Parse("ctrl=super")
	set.Finalize()
	cloned := set.Clone()
	if !set.Equal(cloned) || !cloned.IsRemapped(rm(false, true, false, false)) {
		t.Fatal("clone")
	}
	var other RemapSet
	if set.Equal(&other) {
		t.Fatal("equal empty")
	}
	_ = other.Parse("ctrl=super")
	if !set.Equal(&other) {
		t.Fatal("equal after parse")
	}
}

func TestGhosttyRemapCLI(t *testing.T) {
	var set RemapSet
	if err := set.ParseCLI("ctrl=super"); err != nil {
		t.Fatal(err)
	}
	if set.Count() != 2 {
		t.Fatalf("count = %d", set.Count())
	}
	if err := set.ParseCLI(""); err != nil || set.Count() != 0 {
		t.Fatalf("clear = %v %d", err, set.Count())
	}
	if err := set.ParseCLI("foo=bar"); err != ErrInvalidValue {
		t.Fatalf("invalid = %v", err)
	}
	if err := set.ParseCLI("ctrl"); err != ErrInvalidValue {
		t.Fatalf("missing = %v", err)
	}
}

func TestGhosttyRemapAliases(t *testing.T) {
	cases := []struct {
		value string
		from  RemapMods
		to    RemapMods
	}{
		{"cmd=ctrl", rm(false, false, false, true), rm(false, true, false, false)},
		{"command=alt", rm(false, false, false, true), rm(false, false, true, false)},
		{"opt=super", rm(false, false, true, false), rm(false, false, false, true)},
		{"option=shift", rm(false, false, true, false), rm(true, false, false, false)},
		{"control=super", rm(false, true, false, false), rm(false, false, false, true)},
		{"alt=cmd", rm(false, false, true, false), rm(false, false, false, true)},
	}
	for _, tc := range cases {
		var set RemapSet
		if err := set.Parse(tc.value); err != nil {
			t.Fatalf("%s: %v", tc.value, err)
		}
		set.Finalize()
		from := tc.from
		setSide := func(m *RemapMods, side Side) {
			switch {
			case m.Shift:
				m.Sides.Shift = side
			case m.Ctrl:
				m.Sides.Ctrl = side
			case m.Alt:
				m.Sides.Alt = side
			case m.Super:
				m.Sides.Super = side
			}
		}
		setSide(&from, SideLeft)
		want := tc.to
		setSide(&want, SideLeft)
		if got := set.Apply(from); got != want {
			t.Fatalf("%s: %+v", tc.value, got)
		}
	}
}

func TestGhosttyRemapFormat(t *testing.T) {
	var empty RemapSet
	if got := empty.Format(); got != "key-remap = \n" {
		t.Fatalf("empty = %q", got)
	}
	var set RemapSet
	_ = set.Parse("left_ctrl=super")
	set.Finalize()
	if got := set.Format(); got != "key-remap = left_ctrl=left_super\n" {
		t.Fatalf("single = %q", got)
	}
	var unsided RemapSet
	_ = unsided.Parse("ctrl=super")
	unsided.Finalize()
	got := unsided.Format()
	if !contains(got, "left_ctrl=left_super") || !contains(got, "right_ctrl=left_super") {
		t.Fatalf("unsided = %q", got)
	}
	var right RemapSet
	_ = right.Parse("left_alt=right_ctrl")
	right.Finalize()
	if got := right.Format(); got != "key-remap = left_alt=right_ctrl\n" {
		t.Fatalf("right = %q", got)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
