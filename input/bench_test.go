package input

import "testing"

func BenchmarkKeyEncode(b *testing.B) {
	var enc KeyEncoder
	base := ModeState{}
	kitty := ModeState{KittyKeyboard: uint8(KittyDisambiguate | KittyReportEvents | KittyReportAlternate | KittyReportText)}
	cases := []struct {
		name string
		ev   KeyEvent
		mode ModeState
	}{
		{"Printable", KeyEvent{Rune: 'a'}, base},
		{"CtrlC", KeyEvent{Rune: 'c', Mods: ModCtrl}, base},
		{"ArrowUp", KeyEvent{Key: KeyUp}, base},
		{"ArrowUpKitty", KeyEvent{Key: KeyUp, Action: KeyRelease}, kitty},
		{"F5", KeyEvent{Key: KeyF5}, base},
		{"AltX", KeyEvent{Rune: 'x', Mods: ModAlt}, base},
		{"KittyRune", KeyEvent{Rune: 'a', Text: "a", Mods: ModCtrl, Action: KeyRepeat}, kitty},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = enc.Encode(tc.ev, tc.mode)
			}
		})
	}
}

func BenchmarkMouseEncode(b *testing.B) {
	var enc MouseEncoder
	events := []struct {
		name string
		ev   MouseEvent
		mode ModeState
		opts MouseOptions
	}{
		{"SGRPress", MouseEvent{X: 3, Y: 4, Button: MouseLeft, Action: MousePress}, ModeState{MouseTracking: 3, SGRMouse: true}, MouseOptions{}},
		{"SGRMotion", MouseEvent{X: 3, Y: 4, Button: MouseNone, Action: MouseMotion}, ModeState{MouseTracking: 3, SGRMouse: true}, MouseOptions{}},
	}
	for _, tc := range events {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = enc.EncodeWith(tc.ev, tc.mode, tc.opts)
			}
		})
	}
}

func BenchmarkKeyEncodeTo(b *testing.B) {
	var enc KeyEncoder
	base := ModeState{}
	kitty := ModeState{KittyKeyboard: uint8(KittyDisambiguate | KittyReportEvents | KittyReportAlternate | KittyReportText)}
	cases := []struct {
		name string
		ev   KeyEvent
		mode ModeState
	}{
		{"Printable", KeyEvent{Rune: 'a'}, base},
		{"CtrlC", KeyEvent{Rune: 'c', Mods: ModCtrl}, base},
		{"ArrowUp", KeyEvent{Key: KeyUp}, base},
		{"F5", KeyEvent{Key: KeyF5}, base},
		{"KittyRune", KeyEvent{Rune: 'a', Text: "a", Mods: ModCtrl, Action: KeyRepeat}, kitty},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			buf := make([]byte, 0, 64)
			b.ReportAllocs()
			for b.Loop() {
				buf = enc.EncodeTo(buf[:0], tc.ev, tc.mode)
			}
		})
	}
}

func BenchmarkMouseEncodeTo(b *testing.B) {
	var enc MouseEncoder
	mode := ModeState{MouseTracking: 3, SGRMouse: true}
	ev := MouseEvent{X: 3, Y: 4, Button: MouseLeft, Action: MousePress}
	buf := make([]byte, 0, 64)
	b.ReportAllocs()
	for b.Loop() {
		buf = enc.EncodeTo(buf[:0], ev, mode)
	}
}
