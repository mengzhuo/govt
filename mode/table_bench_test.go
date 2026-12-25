package mode

import "testing"

var benchModeBool bool
var benchModeInt int

func benchModes() []Mode {
	modes := make([]Mode, 0, len(entries))
	for _, e := range entries {
		modes = append(modes, modeFor(e.value, e.ansi))
	}
	return modes
}

func BenchmarkValuesReadWrite(b *testing.B) {
	modes := benchModes()
	var v Values
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		m := modes[i%len(modes)]
		i++
		v.Set(m, !v.Get(m))
		benchModeBool = v.Get(m)
	}
}

func BenchmarkValuesFirstUse(b *testing.B) {
	m, _ := ModeFromInt(2026, false)
	b.ReportAllocs()
	for b.Loop() {
		var v Values
		v.Set(m, true)
		benchModeBool = v.Get(m)
	}
}

func BenchmarkValuesReset(b *testing.B) {
	var v Values
	m, _ := ModeFromInt(2026, false)
	b.ReportAllocs()
	for b.Loop() {
		v.Set(m, true)
		v.Reset()
	}
}

func BenchmarkModeFromInt(b *testing.B) {
	modes := benchModes()
	b.ReportAllocs()
	for b.Loop() {
		n := 0
		for _, m := range modes {
			if _, ok := ModeFromInt(m.Value(), m.ANSI()); ok {
				n++
			}
		}
		benchModeInt = n
	}
}
