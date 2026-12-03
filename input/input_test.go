package input

import (
	"testing"

	"github.com/mengzhuo/govt/mode"
)

func TestKeyEncoder(t *testing.T) {
	e := KeyEncoder{}
	cases := []struct {
		name  string
		ev    KeyEvent
		modes ModeState
		want  string
	}{
		{"printable", KeyEvent{Rune: 'a'}, ModeState{}, "a"},
		{"ctrl", KeyEvent{Rune: 'a', Mods: ModCtrl}, ModeState{}, "\x01"},
		{"alt", KeyEvent{Rune: 'b', Mods: ModAlt}, ModeState{}, "\x1bb"},
		{"up", KeyEvent{Key: KeyUp}, ModeState{}, "\x1b[A"},
		{"up app", KeyEvent{Key: KeyUp}, ModeState{ApplicationCursor: true}, "\x1bOA"},
		{"ctrl right", KeyEvent{Key: KeyRight, Mods: ModCtrl}, ModeState{}, "\x1b[1;5C"},
		{"home", KeyEvent{Key: KeyHome}, ModeState{}, "\x1b[H"},
		{"delete", KeyEvent{Key: KeyDelete}, ModeState{}, "\x1b[3~"},
		{"f5", KeyEvent{Key: KeyF5}, ModeState{}, "\x1b[15~"},
		{"shift f5", KeyEvent{Key: KeyF5, Mods: ModShift}, ModeState{}, "\x1b[15;2~"},
		{"tab", KeyEvent{Key: KeyTab}, ModeState{}, "\t"},
		{"shift tab", KeyEvent{Key: KeyTab, Mods: ModShift}, ModeState{}, "\x1b[Z"},
		{"enter", KeyEvent{Key: KeyEnter}, ModeState{}, "\r"},
	}
	for _, tc := range cases {
		if got := string(e.Encode(tc.ev, tc.modes)); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}

func TestPasteAndFocus(t *testing.T) {
	if got := string(EncodePaste("hi", false)); got != "hi" {
		t.Fatalf("plain paste = %q", got)
	}
	if got := string(EncodePaste("hi", true)); got != "\x1b[200~hi\x1b[201~" {
		t.Fatalf("bracketed paste = %q", got)
	}
	if got := string(EncodeFocus(true)); got != "\x1b[I" {
		t.Fatalf("focus in = %q", got)
	}
	if got := string(EncodeFocus(false)); got != "\x1b[O" {
		t.Fatalf("focus out = %q", got)
	}
}

func TestMouseEncoder(t *testing.T) {
	e := MouseEncoder{}
	sgr := ModeState{MouseTracking: mode.MouseTrackingButton, SGRMouse: true}
	if got := string(e.Encode(MouseEvent{X: 1, Y: 2, Button: MouseLeft, Action: MousePress}, sgr)); got != "\x1b[<0;2;3M" {
		t.Fatalf("sgr press = %q", got)
	}
	if got := string(e.Encode(MouseEvent{X: 1, Y: 2, Button: MouseLeft, Action: MouseRelease}, sgr)); got != "\x1b[<0;2;3m" {
		t.Fatalf("sgr release = %q", got)
	}
	if got := string(e.Encode(MouseEvent{X: 1, Y: 2, Button: MouseLeft, Action: MousePress}, ModeState{MouseTracking: mode.MouseTrackingButton})); got != "\x1b[M \"#" {
		t.Fatalf("normal press = %q", got)
	}
	if got := e.Encode(MouseEvent{}, ModeState{}); got != nil {
		t.Fatalf("off = %v", got)
	}
	if got := string(e.Encode(MouseEvent{X: 0, Y: 0, Button: MouseWheelUp, Action: MousePress, Mods: ModShift}, sgr)); got != "\x1b[<68;1;1M" {
		t.Fatalf("wheel shift = %q", got)
	}
}

func TestEncodeModes(t *testing.T) {
	var ms ModeState
	if ms.MouseTracking != mode.MouseTrackingOff {
		t.Fatalf("default modes = %+v", ms)
	}
}

func TestKeyEncoderBranches(t *testing.T) {
	e := KeyEncoder{}
	cases := []struct {
		ev    KeyEvent
		modes ModeState
		want  string
	}{
		{KeyEvent{Key: KeyF1}, ModeState{}, "\x1bOP"},
		{KeyEvent{Key: KeyF4}, ModeState{}, "\x1bOS"},
		{KeyEvent{Key: KeyF12}, ModeState{}, "\x1b[24~"},
		{KeyEvent{Key: KeyHome}, ModeState{ApplicationCursor: true}, "\x1bOH"},
		{KeyEvent{Key: KeyEnd, Mods: ModCtrl}, ModeState{}, "\x1b[1;5F"},
		{KeyEvent{Key: KeyInsert}, ModeState{}, "\x1b[2~"},
		{KeyEvent{Key: KeyPageDown}, ModeState{}, "\x1b[6~"},
		{KeyEvent{Key: KeyBackspace}, ModeState{}, "\x7f"},
		{KeyEvent{Key: KeyEscape}, ModeState{}, "\x1b"},
		{KeyEvent{Rune: 'A', Mods: ModCtrl}, ModeState{}, "\x01"},
		{KeyEvent{Rune: ' ', Mods: ModCtrl}, ModeState{}, "\x00"},
		{KeyEvent{Rune: 'x', Mods: ModAlt | ModCtrl}, ModeState{}, "\x1b\x18"},
		{KeyEvent{Rune: '!', Mods: ModCtrl}, ModeState{}, "\x01"},
		{KeyEvent{Rune: 'z', Mods: ModSuper}, ModeState{}, "z"},
		{KeyEvent{}, ModeState{}, ""},
	}
	for _, tc := range cases {
		if got := string(e.Encode(tc.ev, tc.modes)); got != tc.want {
			t.Errorf("%+v: got %q want %q", tc.ev, got, tc.want)
		}
	}
	if got := string(e.Encode(KeyEvent{Key: KeyLeft, Mods: ModSuper}, ModeState{})); got != "\x1b[1;9D" {
		t.Fatalf("super left = %q", got)
	}
}

func TestMouseBranches(t *testing.T) {
	e := MouseEncoder{}
	sgr := ModeState{MouseTracking: mode.MouseTrackingAny, SGRMouse: true}
	if got := string(e.Encode(MouseEvent{X: 0, Y: 0, Button: MouseMiddle, Action: MouseMotion}, sgr)); got != "\x1b[<33;1;1M" {
		t.Fatalf("motion = %q", got)
	}
	if got := string(e.Encode(MouseEvent{X: 0, Y: 0, Button: MouseRight, Action: MousePress}, sgr)); got != "\x1b[<2;1;1M" {
		t.Fatalf("right = %q", got)
	}
	if got := string(e.Encode(MouseEvent{X: 0, Y: 0, Button: MouseLeft, Action: MouseRelease}, ModeState{MouseTracking: mode.MouseTrackingButton})); got != "\x1b[M#!!" {
		t.Fatalf("normal release = %q", got)
	}
	if got := string(e.Encode(MouseEvent{X: 0, Y: 0, Button: MouseWheelDown, Action: MousePress, Mods: ModAlt}, sgr)); got != "\x1b[<73;1;1M" {
		t.Fatalf("wheel alt = %q", got)
	}
	if got := string(e.Encode(MouseEvent{X: 0, Y: 0, Button: MouseNone, Action: MousePress}, sgr)); got != "\x1b[<3;1;1M" {
		t.Fatalf("none = %q", got)
	}
	if got := e.Encode(MouseEvent{Action: MouseMotion}, ModeState{MouseTracking: mode.MouseTrackingX10}); got != nil {
		t.Fatalf("x10 motion = %v", got)
	}
}

func TestKittyKeyboardEncoding(t *testing.T) {
	e := KeyEncoder{}
	cases := []struct {
		name  string
		ev    KeyEvent
		modes ModeState
		want  string
	}{
		{"plain disambiguate", KeyEvent{Rune: 'a'}, ModeState{KittyKeyboard: uint8(KittyDisambiguate)}, "a"},
		{"ctrl", KeyEvent{Rune: 'a', Mods: ModCtrl}, ModeState{KittyKeyboard: uint8(KittyDisambiguate)}, "\x1b[97;5u"},
		{"up", KeyEvent{Key: KeyUp}, ModeState{KittyKeyboard: uint8(KittyDisambiguate)}, "\x1b[57352;1u"},
		{"f1", KeyEvent{Key: KeyF1}, ModeState{KittyKeyboard: uint8(KittyDisambiguate)}, "\x1b[57364;1u"},
		{"release", KeyEvent{Rune: 'a', Action: KeyRelease}, ModeState{KittyKeyboard: uint8(KittyDisambiguate)}, "\x1b[97;1:3u"},
		{"repeat event", KeyEvent{Rune: 'a', Action: KeyRepeat}, ModeState{KittyKeyboard: uint8(KittyDisambiguate | KittyReportEvents)}, "\x1b[97;1:2u"},
		{"press event", KeyEvent{Rune: 'a'}, ModeState{KittyKeyboard: uint8(KittyDisambiguate | KittyReportEvents)}, "\x1b[97;1:1u"},
		{"report all", KeyEvent{Rune: 'a'}, ModeState{KittyKeyboard: uint8(KittyReportAll)}, "\x1b[97;1u"},
		{"alternate", KeyEvent{Rune: 'a', ShiftedRune: 'A', BaseRune: 'a', Mods: ModShift}, ModeState{KittyKeyboard: uint8(KittyReportAlternate)}, "\x1b[97:65:97;2u"},
		{"text", KeyEvent{Rune: 'a', Text: "a"}, ModeState{KittyKeyboard: uint8(KittyReportText)}, "\x1b[97;1;97u"},
	}
	for _, tc := range cases {
		if got := string(e.Encode(tc.ev, tc.modes)); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}

func TestModifyOtherKeys(t *testing.T) {
	e := KeyEncoder{}
	cases := []struct {
		ev    KeyEvent
		level uint8
		want  string
	}{
		{KeyEvent{Rune: 'a', Mods: ModCtrl}, 1, "\x1b[27;5;97~"},
		{KeyEvent{Rune: 'A', Mods: ModShift}, 1, "A"},
		{KeyEvent{Rune: 'b', Mods: ModAlt}, 2, "\x1b[27;3;98~"},
		{KeyEvent{Rune: 'a', Mods: ModShift}, 2, "\x1b[27;2;97~"},
		{KeyEvent{Rune: 'a'}, 2, "a"},
		{KeyEvent{Rune: 'a', Mods: ModCtrl, Action: KeyRelease}, 2, ""},
	}
	for _, tc := range cases {
		if got := string(e.Encode(tc.ev, ModeState{ModifyOtherKeys: tc.level})); got != tc.want {
			t.Errorf("%+v level %d: got %q want %q", tc.ev, tc.level, got, tc.want)
		}
	}
	if got := string(e.Encode(KeyEvent{Key: KeyF13}, ModeState{})); got != "\x1b[25~" {
		t.Fatalf("f13 = %q", got)
	}
}
func TestShiftedPrintableKeys(t *testing.T) {
	e := KeyEncoder{}
	cases := []struct {
		name  string
		ev    KeyEvent
		modes ModeState
		want  string
	}{
		{"shift 2", KeyEvent{Rune: '2', Mods: ModShift}, ModeState{}, "@"},
		{"shift letter", KeyEvent{Rune: 'a', Mods: ModShift}, ModeState{}, "A"},
		{"explicit shifted", KeyEvent{Rune: '2', ShiftedRune: '@', Mods: ModShift}, ModeState{}, "@"},
		{"text layout", KeyEvent{Rune: '2', Text: "@", Mods: ModShift}, ModeState{}, "@"},
		{"text only", KeyEvent{Text: "@", Mods: ModShift}, ModeState{}, "@"},
		{"alt shift 2", KeyEvent{Rune: '2', Mods: ModAlt | ModShift}, ModeState{}, "\x1b@"},
		{"modify base", KeyEvent{Rune: '2', Mods: ModShift}, ModeState{ModifyOtherKeys: 2}, "\x1b[27;2;50~"},
		{"modify explicit", KeyEvent{Rune: '2', ShiftedRune: '@', Mods: ModShift}, ModeState{ModifyOtherKeys: 2}, "\x1b[27;2;64~"},
		{"kitty alternate", KeyEvent{Rune: '2', Mods: ModShift}, ModeState{KittyKeyboard: uint8(KittyReportAlternate)}, "\x1b[50:64:50;2u"},
		{"kitty text", KeyEvent{Rune: '2', Mods: ModShift}, ModeState{KittyKeyboard: uint8(KittyReportText)}, "\x1b[50;2;64u"},
	}
	for _, tc := range cases {
		if got := string(e.Encode(tc.ev, tc.modes)); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}
