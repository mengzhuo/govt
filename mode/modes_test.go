package mode

import "testing"

// Ghostty: "ghostty/vt.h Mode" (C macro compatibility is represented by the
// Mode encoding and ANSI bit contract).
func TestGhosttyModeAttributeCompat(t *testing.T) {
	m, ok := ModeFromInt(4, true)
	if !ok || m.Value() != 4 || !m.ANSI() {
		t.Fatalf("mode = %v %v", m, ok)
	}
}

// Ghostty: "modeFromInt matches entries exhaustively"
func TestGhosttyModeFromIntExhaustive(t *testing.T) {
	for _, ansi := range []bool{false, true} {
		for v := 0; v <= 0xffff; v++ {
			var want Mode
			var found bool
			for _, e := range entries {
				if e.ansi == ansi && int(e.value) == v {
					want = modeFor(e.value, e.ansi)
					found = true
					break
				}
			}
			got, ok := ModeFromInt(uint16(v), ansi)
			if ok != found || (found && got != want) {
				t.Fatalf("ModeFromInt(%d, %v) = %v %v, want %v %v", v, ansi, got, ok, want, found)
			}
		}
	}
}

// Ghostty: "ModeState"
func TestGhosttyModeState(t *testing.T) {
	var st Values
	cursor, _ := ModeFromInt(1, false)
	if st.Get(cursor) {
		t.Fatal("cursor initially set")
	}
	st.Set(cursor, true)
	if !st.Get(cursor) {
		t.Fatal("cursor not set")
	}
	st.Save(cursor)
	st.Set(cursor, false)
	if st.Get(cursor) {
		t.Fatal("cursor not cleared")
	}
	if !st.Restore(cursor) || !st.Get(cursor) {
		t.Fatal("cursor not restored")
	}
}

// Ghostty: "ModeState set default updates current and reset value"
func TestGhosttyModeStateSetDefault(t *testing.T) {
	var st Values
	grapheme, _ := ModeFromInt(2027, false)
	st.SetDefault(grapheme, true)
	if !st.Get(grapheme) || !st.Default(grapheme) {
		t.Fatal("default not applied")
	}
	st.Set(grapheme, false)
	if st.Get(grapheme) || !st.Default(grapheme) {
		t.Fatal("default changed")
	}
	st.SetDefault(grapheme, true)
	if !st.Get(grapheme) {
		t.Fatal("re-default not applied")
	}
	st.Set(grapheme, false)
	st.Reset()
	if !st.Get(grapheme) {
		t.Fatal("reset did not restore default")
	}
}

// Ghostty: "default configurable modes"
func TestGhosttyDefaultConfigurable(t *testing.T) {
	grapheme, _ := ModeFromInt(2027, false)
	wrap, _ := ModeFromInt(7, false)
	alt, _ := ModeFromInt(1047, false)
	blink, _ := ModeFromInt(12, false)
	if !DefaultConfigurable(grapheme) || !DefaultConfigurable(wrap) {
		t.Fatal("configurable modes rejected")
	}
	if DefaultConfigurable(alt) || DefaultConfigurable(blink) {
		t.Fatal("non-configurable modes accepted")
	}
}

func TestGhosttyModeReports(t *testing.T) {
	var st Values
	cursor, _ := ModeFromInt(1, false)
	insert, _ := ModeFromInt(4, true)

	r := st.GetReport(Tag{Value: 1})
	if r.State != ReportReset || r.Tag.ANSI {
		t.Fatalf("DEC reset = %+v", r)
	}
	st.Set(cursor, true)
	if r := st.GetReport(Tag{Value: 1}); r.State != ReportSet {
		t.Fatalf("DEC set = %+v", r)
	}

	st.Set(insert, true)
	if r := st.GetReport(Tag{Value: 4, ANSI: true}); r.State != ReportSet || !r.Tag.ANSI {
		t.Fatalf("ANSI set = %+v", r)
	}

	if r := st.GetReport(Tag{Value: 117}); r.State != ReportPermanentlyReset {
		t.Fatalf("DECECM = %+v", r)
	}
	for _, value := range []uint16{1, 5, 7, 10, 11, 13, 14, 15, 16, 17, 18, 19} {
		if _, ok := ModeFromInt(value, true); ok {
			t.Fatalf("ANSI mode %d unexpectedly set", value)
		}
		if r := st.GetReport(Tag{Value: value, ANSI: true}); r.State != ReportPermanentlyReset {
			t.Fatalf("ANSI %d = %+v", value, r)
		}
	}
	if r := st.GetReport(Tag{Value: 9, ANSI: true}); r.State != ReportNotRecognized {
		t.Fatalf("unknown ANSI = %+v", r)
	}
	if r := st.GetReport(Tag{Value: 9999}); r.State != ReportNotRecognized {
		t.Fatalf("unknown DEC = %+v", r)
	}
	for _, tag := range []Tag{{Value: 32772, ANSI: true}, {Value: 32885}} {
		if r := st.GetReport(tag); r.State != ReportNotRecognized || r.Tag != tag {
			t.Fatalf("large %+v = %+v", tag, r)
		}
	}
}

func TestGhosttyModeReportEncoding(t *testing.T) {
	cases := []struct {
		r    Report
		want string
	}{
		{Report{Tag: Tag{Value: 1}, State: ReportSet}, "\x1b[?1;1$y"},
		{Report{Tag: Tag{Value: 1}, State: ReportReset}, "\x1b[?1;2$y"},
		{Report{Tag: Tag{Value: 4, ANSI: true}, State: ReportSet}, "\x1b[4;1$y"},
		{Report{Tag: Tag{Value: 9999}, State: ReportNotRecognized}, "\x1b[?9999;0$y"},
		{Report{Tag: Tag{Value: 65535}, State: ReportPermanentlyReset}, "\x1b[?65535;4$y"},
	}
	for _, tc := range cases {
		if got := tc.r.Encode(); got != tc.want {
			t.Errorf("encode = %q, want %q", got, tc.want)
		}
	}
	if got := len(Report{Tag: Tag{Value: 65535}, State: ReportPermanentlyReset}.Encode()); got != MaxReportSize {
		t.Fatalf("max size = %d, want %d", got, MaxReportSize)
	}
}

// Values previously stored unsupported mode keys in maps. Keep that behavior
// while supported modes use the compact indexed store.
func TestValuesUnsupportedModeCompatibility(t *testing.T) {
	var st Values
	m := Mode(0x7ffd)
	if _, ok := modeIndexOf(m); ok {
		t.Fatal("test mode unexpectedly supported")
	}
	if st.Get(m) || st.Default(m) {
		t.Fatal("unset unsupported mode is true")
	}
	st.Set(m, true)
	if !st.Get(m) {
		t.Fatal("unsupported Set lost")
	}
	st.Save(m)
	st.Set(m, false)
	if st.Get(m) {
		t.Fatal("unsupported clear lost")
	}
	if !st.Restore(m) || !st.Get(m) {
		t.Fatal("unsupported Restore failed")
	}
	st.SetDefault(m, true)
	st.Set(m, false)
	st.Reset()
	if !st.Get(m) || !st.Default(m) {
		t.Fatal("unsupported default not restored by Reset")
	}
	if st.Restore(m) {
		t.Fatal("Reset did not clear saved unsupported value")
	}
}

func TestValuesFirstUseNoAllocs(t *testing.T) {
	m, _ := ModeFromInt(2026, false)
	allocs := testing.AllocsPerRun(10, func() {
		var st Values
		st.Set(m, true)
		benchModeBool = st.Get(m)
	})
	if allocs != 0 {
		t.Fatalf("first-use Values allocs = %v, want 0", allocs)
	}
}
