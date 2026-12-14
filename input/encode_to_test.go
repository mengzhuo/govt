package input

import (
	"bytes"
	"testing"
)

func TestEncodeToMatchesEncode(t *testing.T) {
	var keys KeyEncoder
	modes := []ModeState{
		{},
		{KittyKeyboard: uint8(KittyDisambiguate | KittyReportEvents | KittyReportAlternate | KittyReportText)},
		{ModifyOtherKeys: 2},
	}
	events := []KeyEvent{
		{Rune: 'a', Text: "a"},
		{Rune: 'c', Mods: ModCtrl},
		{Key: KeyUp},
		{Key: KeyF5},
		{Key: KeyUp, Action: KeyRelease},
		{},
		{Rune: 'x', Mods: ModAlt},
		{Key: KeyEnter, Text: "\r"},
	}
	for mi, m := range modes {
		for ei, ev := range events {
			want := keys.Encode(ev, m)
			prefix := []byte("pre")
			got := keys.EncodeTo(prefix, ev, m)
			expected := append(append([]byte{}, prefix...), want...)
			if !bytes.Equal(got, expected) {
				t.Fatalf("mode %d event %d: EncodeTo = %q, want %q", mi, ei, got, expected)
			}
			if got := keys.EncodeTo(nil, ev, m); !bytes.Equal(got, want) {
				t.Fatalf("mode %d event %d: EncodeTo(nil) = %q, want %q", mi, ei, got, want)
			}
		}
	}
	var mouse MouseEncoder
	mouseModes := []ModeState{
		{MouseTracking: 3, SGRMouse: true},
		{MouseTracking: 3, URXVTMouse: true},
		{MouseTracking: 3},
	}
	mouseEvents := []MouseEvent{
		{X: 1, Y: 2, Button: MouseLeft, Action: MousePress},
		{X: 1, Y: 2, Button: MouseNone, Action: MouseMotion},
		{X: 1, Y: 2, Button: MouseLeft, Action: MouseRelease},
	}
	for mi, m := range mouseModes {
		for ei, ev := range mouseEvents {
			want := mouse.Encode(ev, m)
			got := mouse.EncodeTo([]byte("p"), ev, m)
			expected := append([]byte("p"), want...)
			if !bytes.Equal(got, expected) {
				t.Fatalf("mouse mode %d event %d: %q != %q", mi, ei, got, expected)
			}
			if got := mouse.EncodeWithTo([]byte("p"), ev, m, MouseOptions{}); len(got) < 1 {
				t.Fatalf("EncodeWithTo mode %d event %d = %q", mi, ei, got)
			}
		}
	}
	seq := KittySequence{Key: 127, Final: 'u', Text: "A", Event: KittyEventRelease}
	want := seq.Encode()
	if got := seq.EncodeTo([]byte("p")); !bytes.Equal(got, append([]byte("p"), want...)) {
		t.Fatalf("KittySequence EncodeTo = %q", got)
	}
}
