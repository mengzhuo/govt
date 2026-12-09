package input

import (
	"testing"

	"github.com/mengzhuo/govt/mode"
)

func kittyMode(flags KittyFlags) mode.State {
	return mode.State{KittyKeyboard: uint8(flags)}
}

func TestGhosttyKeyEncodeKittyPlain(t *testing.T) {
	enc := KeyEncoder{}
	ev := KeyEvent{Rune: 'a', Text: "abcd"}
	if got := string(enc.Encode(ev, kittyMode(KittyDisambiguate))); got != "abcd" {
		t.Fatalf("plain = %q", got)
	}
	ev.Action = KeyRepeat
	ev.Text = "a"
	if got := string(enc.Encode(ev, kittyMode(KittyDisambiguate))); got != "a" {
		t.Fatalf("repeat = %q", got)
	}
}

func TestGhosttyKeyEncodeKittySpecial(t *testing.T) {
	enc := KeyEncoder{}
	modes := kittyMode(KittyDisambiguate)
	if got := string(enc.Encode(KeyEvent{Key: KeyEnter}, modes)); got != "\r" {
		t.Fatalf("enter = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyBackspace}, modes)); got != "\x7f" {
		t.Fatalf("backspace = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyTab}, modes)); got != "\t" {
		t.Fatalf("tab = %q", got)
	}
	for _, k := range []Key{KeyEnter, KeyBackspace, KeyTab} {
		got := enc.Encode(KeyEvent{Key: k, Action: KeyRelease}, kittyMode(KittyDisambiguate|KittyReportEvents))
		if len(got) != 0 {
			t.Fatalf("release key=%v = %q", k, got)
		}
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyEnter, Action: KeyRelease}, kittyMode(KittyDisambiguate|KittyReportEvents|KittyReportAll))); got != "\x1b[13;1:3u" {
		t.Fatalf("enter release = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyBackspace, Action: KeyRelease}, kittyMode(KittyDisambiguate|KittyReportEvents|KittyReportAll))); got != "\x1b[127;1:3u" {
		t.Fatalf("backspace release = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyTab, Action: KeyRelease}, kittyMode(KittyDisambiguate|KittyReportEvents|KittyReportAll))); got != "\x1b[9;1:3u" {
		t.Fatalf("tab release = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyShift(t *testing.T) {
	enc := KeyEncoder{}
	modes := kittyMode(KittyDisambiguate)
	if got := string(enc.Encode(KeyEvent{Key: KeyBackspace, Mods: ModShift}, modes)); got != "\x1b[127;2u" {
		t.Fatalf("shift backspace = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyEnter, Mods: ModShift}, modes)); got != "\x1b[13;2u" {
		t.Fatalf("shift enter = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyTab, Mods: ModShift}, modes)); got != "\x1b[9;2u" {
		t.Fatalf("shift tab = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyDelete(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Key: KeyDelete}, kittyMode(KittyDisambiguate))); got != "\x1b[3~" {
		t.Fatalf("delete = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyEnterAll(t *testing.T) {
	enc := KeyEncoder{}
	flags := KittyDisambiguate | KittyReportEvents | KittyReportAlternate | KittyReportAll | KittyReportText
	if got := string(enc.Encode(KeyEvent{Key: KeyEnter}, kittyMode(flags))); got != "\x1b[13u" {
		t.Fatalf("enter all = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyShiftA(t *testing.T) {
	enc := KeyEncoder{}
	modes := kittyMode(KittyDisambiguate | KittyReportAlternate)
	ev := KeyEvent{Rune: 'a', ShiftedRune: 'A', Mods: ModShift}
	if got := string(enc.Encode(ev, modes)); got != "\x1b[97:65;2u" {
		t.Fatalf("shift+a = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyMatchingAlt(t *testing.T) {
	enc := KeyEncoder{}
	modes := kittyMode(KittyDisambiguate | KittyReportAlternate)
	ev := KeyEvent{Rune: 'A', BaseRune: 'a', Mods: ModShift}
	if got := string(enc.Encode(ev, modes)); got != "\x1b[65::97;2u" {
		t.Fatalf("alt = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyUp(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Key: KeyUp}, kittyMode(KittyDisambiguate))); got != "\x1b[A" {
		t.Fatalf("up = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyAltBackspace(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Key: KeyBackspace, Mods: ModAlt}, kittyMode(KittyDisambiguate))); got != "\x1b[127;3u" {
		t.Fatalf("alt backspace = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyComposing(t *testing.T) {
	enc := KeyEncoder{}
	if got := enc.Encode(KeyEvent{Rune: 'a', Mods: ModShift, Composing: true}, kittyMode(KittyDisambiguate)); len(got) != 0 {
		t.Fatalf("composing = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyAssociated(t *testing.T) {
	enc := KeyEncoder{}
	flags := KittyDisambiguate | KittyReportAll | KittyReportAlternate | KittyReportAssociated
	ev := KeyEvent{Rune: 'j', ShiftedRune: 'J', Text: "J", Unshifted: 'j', Mods: ModShift}
	if got := string(enc.Encode(ev, kittyMode(flags))); got != "\x1b[106:74;2;74u" {
		t.Fatalf("associated = %q", got)
	}
	ev.Action = KeyRelease
	if got := string(enc.Encode(ev, kittyMode(flags|KittyReportEvents))); got != "\x1b[106:74;2:3u" {
		t.Fatalf("release = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyAssociatedCtrl(t *testing.T) {
	enc := KeyEncoder{}
	flags := KittyDisambiguate | KittyReportAll | KittyReportAlternate | KittyReportAssociated
	ev := KeyEvent{Rune: 'j', Text: "j", Mods: ModCtrl}
	if got := string(enc.Encode(ev, kittyMode(flags))); got != "\x1b[106;5u" {
		t.Fatalf("ctrl = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyCtrl(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Rune: 'c', Mods: ModCtrl}, mode.State{})); got != "\x03" {
		t.Fatalf("ctrl+c = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Rune: ' ', Mods: ModCtrl}, mode.State{})); got != "\x00" {
		t.Fatalf("ctrl+space = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyBackspaceMods(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Key: KeyBackspace, Mods: ModCtrl | ModShift}, mode.State{})); got != "\x08" {
		t.Fatalf("ctrl+shift+backspace = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyBackspace, Mods: ModCtrl | ModShift | ModAlt}, mode.State{})); got != "\x1b\x08" {
		t.Fatalf("ctrl+alt+shift+backspace = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyAlt(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Rune: 'c', Mods: ModAlt}, mode.State{})); got != "\x1bc" {
		t.Fatalf("alt+c = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyFunction(t *testing.T) {
	enc := KeyEncoder{}
	cases := []struct {
		key  Key
		want string
	}{
		{KeyF1, "\x1b[1;5P"},
		{KeyF2, "\x1b[1;5Q"},
		{KeyF3, "\x1b[13;5~"},
		{KeyF4, "\x1b[1;5S"},
		{KeyF5, "\x1b[15;5~"},
	}
	for _, tc := range cases {
		if got := string(enc.Encode(KeyEvent{Key: tc.key, Mods: ModCtrl}, mode.State{})); got != tc.want {
			t.Errorf("%v = %q want %q", tc.key, got, tc.want)
		}
	}
}

func TestGhosttyKeyEncodeDeadKey(t *testing.T) {
	enc := KeyEncoder{}
	flags := kittyMode(KittyDisambiguate | KittyReportAll | KittyReportAlternate | KittyReportAssociated)
	if got := string(enc.Encode(KeyEvent{Key: KeyEnter, Text: "A"}, flags)); got != "A" {
		t.Fatalf("kitty enter = %q", got)
	}
	if got := enc.Encode(KeyEvent{Key: KeyBackspace, Text: "A"}, flags); len(got) != 0 {
		t.Fatalf("kitty backspace = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyEnter, Text: "A"}, mode.State{})); got != "A" {
		t.Fatalf("legacy enter = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyEscape, Text: "A"}, mode.State{})); got != "A" {
		t.Fatalf("legacy esc = %q", got)
	}
	if got := enc.Encode(KeyEvent{Key: KeyBackspace, Text: "A"}, mode.State{}); len(got) != 0 {
		t.Fatalf("legacy backspace = %q", got)
	}
}

func TestGhosttyKeyEncodeDeleteAltOmit(t *testing.T) {
	enc := KeyEncoder{}
	flags := kittyMode(KittyDisambiguate | KittyReportAlternate | KittyReportAll)
	if got := string(enc.Encode(KeyEvent{Key: KeyDelete, Text: "\x7f"}, flags)); got != "\x1b[3~" {
		t.Fatalf("delete = %q", got)
	}
}

func TestGhosttyKeyEncodeBackspaceReportAll(t *testing.T) {
	enc := KeyEncoder{}
	flags := kittyMode(KittyDisambiguate | KittyReportEvents | KittyReportAlternate | KittyReportAll | KittyReportAssociated)
	if got := string(enc.Encode(KeyEvent{Key: KeyBackspace}, flags)); got != "\x1b[127u" {
		t.Fatalf("backspace = %q", got)
	}
}

func TestGhosttyKeyEncodeBackspaceDECBKM(t *testing.T) {
	enc := KeyEncoder{}
	cases := []struct {
		ctrl bool
		bkm  bool
		want string
	}{
		{false, false, "\x7f"},
		{true, false, "\x08"},
		{false, true, "\x08"},
		{true, true, "\x7f"},
	}
	for _, tc := range cases {
		mods := Modifiers(0)
		if tc.ctrl {
			mods = ModCtrl
		}
		got := string(enc.Encode(KeyEvent{Key: KeyBackspace, Mods: mods}, mode.State{BackarrowKey: tc.bkm}))
		if got != tc.want {
			t.Errorf("ctrl=%v bkm=%v = %q want %q", tc.ctrl, tc.bkm, got, tc.want)
		}
	}
}

func TestGhosttyKeyEncodeLegacyAltEscape(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Key: KeyEscape, Mods: ModAlt}, mode.State{})); got != "\x1b\x1b" {
		t.Fatalf("alt esc = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyEscape, Mods: ModAlt}, mode.State{ModifyOtherKeys: 2})); got != "\x1b[27;3;27~" {
		t.Fatalf("alt esc mok = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyCtrlShiftMinus(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Rune: '-', Text: "_", Mods: ModCtrl | ModShift}, mode.State{})); got != "\x1f" {
		t.Fatalf("ctrl+shift+minus = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyCtrlAltC(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Rune: 'c', Mods: ModCtrl | ModAlt}, mode.State{})); got != "\x1b\x03" {
		t.Fatalf("ctrl+alt+c = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyAltE(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Rune: 'e', Mods: ModAlt}, mode.State{})); got != "\x1be" {
		t.Fatalf("alt+e = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyAltUnicode(t *testing.T) {
	enc := KeyEncoder{}
	for _, s := range []string{"é", "ő", "界", "😀"} {
		ev := KeyEvent{Rune: []rune(s)[0], Text: s, Mods: ModAlt}
		if got := string(enc.Encode(ev, mode.State{})); got != "\x1b"+s {
			t.Fatalf("alt+%s = %q", s, got)
		}
	}
}

func TestGhosttyKeyEncodeLegacyModifyOther(t *testing.T) {
	enc := KeyEncoder{}
	cases := []struct {
		ev   KeyEvent
		mods ModeState
		want string
	}{
		{KeyEvent{Rune: 'h', Text: "H", Mods: ModCtrl | ModShift}, mode.State{ModifyOtherKeys: 2}, "\x1b[27;6;72~"},
		{KeyEvent{Rune: 'p', Text: "p", Mods: ModCtrl}, mode.State{ModifyOtherKeys: 2}, "\x1b[27;5;112~"},
		{KeyEvent{Rune: 'p', Text: "p", Mods: ModCtrl}, mode.State{}, "\x10"},
	}
	for _, tc := range cases {
		if got := string(enc.Encode(tc.ev, tc.mods)); got != tc.want {
			t.Errorf("%+v = %q want %q", tc.ev, got, tc.want)
		}
	}
}

func TestGhosttyKeyEncodeLegacyFixterm(t *testing.T) {
	enc := KeyEncoder{}
	cases := []struct {
		ev   KeyEvent
		want string
	}{
		{KeyEvent{Rune: 'i', Text: "i", Mods: ModCtrl}, "\x1b[105;5u"},
		{KeyEvent{Rune: 'm', Text: "m", Mods: ModCtrl}, "\x1b[109;5u"},
		{KeyEvent{Rune: '[', Text: "[", Mods: ModCtrl}, "\x1b[91;5u"},
		{KeyEvent{Rune: '2', Text: "@", Mods: ModCtrl | ModShift}, "\x1b[64;5u"},
		{KeyEvent{Rune: 'm', Text: "M", Mods: ModCtrl | ModShift}, "\x1b[109;6u"},
	}
	for _, tc := range cases {
		if got := string(enc.Encode(tc.ev, mode.State{})); got != tc.want {
			t.Errorf("%+v = %q want %q", tc.ev, got, tc.want)
		}
	}
}

func TestGhosttyKeyEncodeLegacyShiftUp(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Key: KeyUp, Mods: ModShift}, mode.State{})); got != "\x1b[1;2A" {
		t.Fatalf("shift up = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyKeypad(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Key: KeyNumpadEnter}, mode.State{})); got != "\r" {
		t.Fatalf("keypad enter = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyNumpad1, Text: "1"}, mode.State{})); got != "1" {
		t.Fatalf("keypad1 = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyNumpad1, Text: "1"}, mode.State{ApplicationKeypad: true})); got != "\x1bOq" {
		t.Fatalf("keypad app = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyNumpad1, Text: "1", Mods: ModCtrl}, mode.State{ApplicationKeypad: true})); got != "\x1bO5q" {
		t.Fatalf("keypad app ctrl = %q", got)
	}
}

func TestGhosttyKeyEncodeCtrlShiftNoSeq(t *testing.T) {
	enc := KeyEncoder{}
	for _, r := range []rune{'c', 'C'} {
		if got := enc.Encode(KeyEvent{Rune: r, Mods: ModCtrl | ModShift}, mode.State{}); len(got) != 0 {
			t.Errorf("%c = %q", r, got)
		}
	}
}

func TestGhosttyKeyEncodeLegacyF13F25(t *testing.T) {
	enc := KeyEncoder{}
	cases := []struct {
		key  Key
		code int
	}{
		{KeyF13, 25}, {KeyF14, 26}, {KeyF15, 28}, {KeyF16, 29},
		{KeyF17, 31}, {KeyF18, 32}, {KeyF19, 33}, {KeyF20, 34},
		{KeyF21, 42}, {KeyF22, 43}, {KeyF23, 44}, {KeyF24, 45}, {KeyF25, 46},
	}
	for _, tc := range cases {
		want := "\x1b[" + itoa(tc.code) + "~"
		if got := string(enc.Encode(KeyEvent{Key: tc.key}, mode.State{})); got != want {
			t.Errorf("f%v = %q want %q", tc.key, got, want)
		}
		want = "\x1b[" + itoa(tc.code) + ";5~"
		if got := string(enc.Encode(KeyEvent{Key: tc.key, Mods: ModCtrl}, mode.State{ModifyOtherKeys: 2})); got != want {
			t.Errorf("ctrl f%v = %q want %q", tc.key, got, want)
		}
	}
}

func TestGhosttyKeyEncodeLegacyHelpMenu(t *testing.T) {
	enc := KeyEncoder{}
	cases := []struct {
		key  Key
		code int
	}{{KeyHelp, 28}, {KeyContextMenu, 29}}
	for _, tc := range cases {
		want := "\x1b[" + itoa(tc.code) + "~"
		if got := string(enc.Encode(KeyEvent{Key: tc.key}, mode.State{})); got != want {
			t.Errorf("%v = %q want %q", tc.key, got, want)
		}
		want = "\x1b[" + itoa(tc.code) + ";5~"
		if got := string(enc.Encode(KeyEvent{Key: tc.key, Mods: ModCtrl}, mode.State{ModifyOtherKeys: 2})); got != want {
			t.Errorf("ctrl %v = %q want %q", tc.key, got, want)
		}
	}
}

func TestGhosttyKeyEncodeLegacyUnicodeCtrl(t *testing.T) {
	enc := KeyEncoder{}
	ev := KeyEvent{Rune: 'ő', Text: "ő", Mods: ModCtrl}
	if got := string(enc.Encode(ev, mode.State{})); got != "\x1b[337;5u" {
		t.Fatalf("hu = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacySuperEmpty(t *testing.T) {
	enc := KeyEncoder{}
	for _, mods := range []Modifiers{ModSuper, ModSuper | ModShift} {
		if got := enc.Encode(KeyEvent{Rune: 'b', Text: "B", Mods: mods}, mode.State{}); len(got) != 0 {
			t.Fatalf("super = %q", got)
		}
	}
}

func TestGhosttyKeyEncodeLegacyKeypadNumLock(t *testing.T) {
	enc := KeyEncoder{}
	ev := KeyEvent{Key: KeyNumpad1, Text: "1", Mods: ModNumLock}
	if got := string(enc.Encode(ev, mode.State{ApplicationKeypad: true})); got != "\x1bOq" {
		t.Fatalf("numlock = %q", got)
	}
	ev.Mods = 0
	if got := string(enc.Encode(ev, mode.State{ApplicationKeypad: true, IgnoreKeypadNumLock: true})); got != "1" {
		t.Fatalf("ignore = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyModifierKeys(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Key: KeyShiftLeft}, kittyMode(KittyDisambiguate|KittyReportAlternate))); got != "" {
		t.Fatalf("shift left = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyShiftLeft}, kittyMode(KittyDisambiguate|KittyReportAll))); got != "\x1b[57441u" {
		t.Fatalf("shift left all = %q", got)
	}
	all := kittyMode(KittyDisambiguate | KittyReportEvents | KittyReportAlternate | KittyReportAll | KittyReportAssociated)
	if got := string(enc.Encode(KeyEvent{Key: KeyControlLeft, Mods: ModCtrl}, all)); got != "\x1b[57442;5u" {
		t.Fatalf("ctrl left = %q", got)
	}
	if got := string(enc.Encode(KeyEvent{Key: KeyControlLeft, Mods: ModCtrl, Action: KeyRelease}, all)); got != "\x1b[57442;5:3u" {
		t.Fatalf("ctrl release = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyComposingModifier(t *testing.T) {
	enc := KeyEncoder{}
	ev := KeyEvent{Key: KeyShiftLeft, Mods: ModShift, Composing: true}
	if got := string(enc.Encode(ev, kittyMode(KittyDisambiguate|KittyReportAll))); got != "\x1b[57441;2u" {
		t.Fatalf("composing modifier = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyShiftTab(t *testing.T) {
	enc := KeyEncoder{}
	ev := KeyEvent{Key: KeyTab, Mods: ModShift}
	if got := string(enc.Encode(ev, kittyMode(KittyDisambiguate|KittyReportAlternate))); got != "\x1b[9;2u" {
		t.Fatalf("shift tab = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyAltText(t *testing.T) {
	enc := KeyEncoder{}
	flags := KittyDisambiguate | KittyReportAll | KittyReportAlternate | KittyReportAssociated
	ev := KeyEvent{Rune: 'w', Text: "∑", Mods: ModAlt}
	if got := string(enc.Encode(ev, kittyMode(flags))); got != "\x1b[119;3;8721u" {
		t.Fatalf("alt text = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyNumpad(t *testing.T) {
	enc := KeyEncoder{}
	flags := kittyMode(KittyDisambiguate | KittyReportEvents | KittyReportAlternate | KittyReportAll | KittyReportAssociated)
	if got := string(enc.Encode(KeyEvent{Key: KeyNumpad1, Text: "1"}, flags)); got != "\x1b[57400;;49u" {
		t.Fatalf("numpad = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyRuAlternates(t *testing.T) {
	enc := KeyEncoder{}
	flags := kittyMode(KittyDisambiguate | KittyReportAll | KittyReportAlternate | KittyReportAssociated)
	ev := KeyEvent{Rune: 1095, BaseRune: 59, Text: "ч"}
	if got := string(enc.Encode(ev, flags)); got != "\x1b[1095::59;;1095u" {
		t.Fatalf("ru = %q", got)
	}
	ev = KeyEvent{Rune: 1095, ShiftedRune: 1063, BaseRune: 59, Text: "Ч", Mods: ModShift}
	if got := string(enc.Encode(ev, flags)); got != "\x1b[1095:1063:59;2;1063u" {
		t.Fatalf("ru shift = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyHuRelease(t *testing.T) {
	enc := KeyEncoder{}
	flags := kittyMode(KittyDisambiguate | KittyReportAll | KittyReportAlternate | KittyReportAssociated | KittyReportEvents)
	ev := KeyEvent{Rune: 337, BaseRune: 91, Mods: ModCtrl, Action: KeyRelease}
	if got := string(enc.Encode(ev, flags)); got != "\x1b[337::91;5:3u" {
		t.Fatalf("hu release = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyUpUtf8(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Key: KeyUp, Text: "\x1e"}, kittyMode(KittyDisambiguate))); got != "\x1b[A" {
		t.Fatalf("up utf8 = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyCapsLock(t *testing.T) {
	enc := KeyEncoder{}
	flags := kittyMode(KittyDisambiguate | KittyReportAll | KittyReportAlternate | KittyReportAssociated)
	ev := KeyEvent{Rune: 'j', Text: "J", Mods: ModCapsLock}
	if got := string(enc.Encode(ev, flags)); got != "\x1b[106;65;74u" {
		t.Fatalf("caps = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyColon(t *testing.T) {
	enc := KeyEncoder{}
	flags := kittyMode(KittyDisambiguate | KittyReportAll | KittyReportAlternate | KittyReportAssociated)
	ev := KeyEvent{Rune: ';', ShiftedRune: ':', Text: ":", Mods: ModShift}
	if got := string(enc.Encode(ev, flags)); got != "\x1b[59:58;2;58u" {
		t.Fatalf("colon = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyTextFallback(t *testing.T) {
	enc := KeyEncoder{}
	flags := kittyMode(KittyDisambiguate | KittyReportEvents | KittyReportAlternate | KittyReportAssociated)
	ev := KeyEvent{Rune: '!', Text: "!", Mods: ModShift, Action: KeyRepeat}
	if got := string(enc.Encode(ev, flags)); got != "!" {
		t.Fatalf("repeat = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyAltDigit(t *testing.T) {
	enc := KeyEncoder{}
	ev := KeyEvent{Rune: '8', Text: "8", Mods: ModAlt}
	if got := string(enc.Encode(ev, mode.State{ModifyOtherKeys: 2})); got != "\x1b[27;3;56~" {
		t.Fatalf("alt+8 = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyBackspaceDEL(t *testing.T) {
	enc := KeyEncoder{}
	for _, bkm := range []bool{false, true} {
		want := "\x7f"
		if bkm {
			want = "\x08"
		}
		ev := KeyEvent{Key: KeyBackspace, Text: "\x7f"}
		if got := string(enc.Encode(ev, mode.State{BackarrowKey: bkm})); got != want {
			t.Errorf("bkm=%v = %q want %q", bkm, got, want)
		}
	}
}

func TestGhosttyKeyEncodeKittyMacAlt(t *testing.T) {
	enc := KeyEncoder{}
	flags := kittyMode(KittyDisambiguate | KittyReportAll | KittyReportAlternate | KittyReportAssociated)
	m := mode.State{KittyKeyboard: uint8(KittyDisambiguate | KittyReportAll | KittyReportAlternate | KittyReportAssociated), MacosOptionAsAlt: true}
	ev := KeyEvent{Rune: 'w', Text: "∑", Mods: ModAlt}
	if got := string(enc.Encode(ev, m)); got != "\x1b[119;3u" {
		t.Fatalf("mac alt = %q", got)
	}
	ev.Mods = 0
	if got := string(enc.Encode(ev, m)); got != "\x1b[119;;8721u" {
		t.Fatalf("mac no alt = %q", got)
	}
	_ = flags
}

func TestGhosttyKeyEncodeLegacyBackspaceModifyOther(t *testing.T) {
	enc := KeyEncoder{}
	ev := KeyEvent{Key: KeyBackspace, Mods: ModCtrl | ModAlt | ModShift}
	if got := string(enc.Encode(ev, mode.State{ModifyOtherKeys: 2})); got != "\x1b[27;8;127~" {
		t.Fatalf("backspace mok = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyCapsCtrl(t *testing.T) {
	enc := KeyEncoder{}
	ev := KeyEvent{Rune: 'c', Text: "C", Mods: ModCtrl | ModCapsLock}
	if got := string(enc.Encode(ev, mode.State{})); got != "\x03" {
		t.Fatalf("caps ctrl = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyComposedReportAll(t *testing.T) {
	enc := KeyEncoder{}
	flags := kittyMode(KittyDisambiguate | KittyReportEvents | KittyReportAlternate | KittyReportAll | KittyReportAssociated)
	ev := KeyEvent{Text: "û"}
	if got := string(enc.Encode(ev, flags)); got != "û" {
		t.Fatalf("composed = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyKeypadModifyOther(t *testing.T) {
	enc := KeyEncoder{}
	ev := KeyEvent{Key: KeyNumpad1, Text: "1", Mods: ModCtrl}
	if got := string(enc.Encode(ev, mode.State{ModifyOtherKeys: 2})); got != "1" {
		t.Fatalf("keypad mok = %q", got)
	}
}

func TestGhosttyKeyEncodeCtrlSeqNone(t *testing.T) {
	enc := KeyEncoder{}
	if got := string(enc.Encode(KeyEvent{Rune: 'c', Text: "c"}, mode.State{})); got != "c" {
		t.Fatalf("no ctrl = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyAltCyrillic(t *testing.T) {
	enc := KeyEncoder{}
	ev := KeyEvent{Rune: 'ф', Text: "ф", Mods: ModAlt}
	if got := string(enc.Encode(ev, mode.State{})); got != "\x1bф" {
		t.Fatalf("alt+ф = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyTextFallbackRelease(t *testing.T) {
	enc := KeyEncoder{}
	for _, reportAll := range []bool{false, true} {
		flags := KittyDisambiguate | KittyReportEvents | KittyReportAlternate | KittyReportAssociated
		if reportAll {
			flags |= KittyReportAll
		}
		ev := KeyEvent{Rune: '!', Text: "!", Mods: ModShift, Action: KeyRelease}
		if got := enc.Encode(ev, kittyMode(flags)); len(got) != 0 {
			t.Fatalf("release reportAll=%v = %q", reportAll, got)
		}
	}
}

func TestGhosttyKeyEncodeKittyRuCaps(t *testing.T) {
	enc := KeyEncoder{}
	flags := kittyMode(KittyDisambiguate | KittyReportAll | KittyReportAlternate | KittyReportAssociated)
	ev := KeyEvent{Rune: 1095, BaseRune: 59, Text: "Ч", Mods: ModCapsLock}
	if got := string(enc.Encode(ev, flags)); got != "\x1b[1095::59;65;1063u" {
		t.Fatalf("ru caps = %q", got)
	}
}

func TestGhosttyKeyEncodeSideCases(t *testing.T) {
	enc := KeyEncoder{}
	for i := 0; i < 2; i++ {
		if got := string(enc.Encode(KeyEvent{Key: KeyTab, Mods: ModShift}, mode.State{})); got != "\x1b[Z" {
			t.Fatalf("shift tab %d = %q", i, got)
		}
	}
	if got := string(enc.Encode(KeyEvent{Rune: 'c', Text: "c", Mods: ModCtrl}, mode.State{})); got != "\x03" {
		t.Fatalf("right ctrl = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyConsumedMods(t *testing.T) {
	enc := KeyEncoder{}
	ev := KeyEvent{Rune: 'h', Text: "H", Mods: ModCtrl | ModShift, ConsumedMods: ModShift}
	if got := string(enc.Encode(ev, mode.State{ModifyOtherKeys: 2})); got != "\x1b[27;6;72~" {
		t.Fatalf("consumed = %q", got)
	}
}

func TestGhosttyKeyEncodeKittyAltOptionFalse(t *testing.T) {
	enc := KeyEncoder{}
	flags := kittyMode(KittyDisambiguate | KittyReportAll | KittyReportAlternate | KittyReportAssociated)
	ev := KeyEvent{Rune: 'w', Text: "∑", Mods: ModAlt}
	if got := string(enc.Encode(ev, flags)); got != "\x1b[119;3;8721u" {
		t.Fatalf("alt option false = %q", got)
	}
}

func TestGhosttyKeyEncodeCtrlSeqRussian(t *testing.T) {
	enc := KeyEncoder{}
	ev := KeyEvent{Rune: 'с', Text: "с", Physical: 'c', Mods: ModCtrl}
	if got := string(enc.Encode(ev, mode.State{})); got != "\x03" {
		t.Fatalf("ru ctrl = %q", got)
	}
	ev.Mods = ModCtrl | ModShift
	if got := enc.Encode(ev, mode.State{}); len(got) != 0 {
		t.Fatalf("ru shift = %q", got)
	}
	ev.Mods = ModCtrl | ModAlt
	if got := string(enc.Encode(ev, mode.State{})); got != "\x1b\x03" {
		t.Fatalf("ru alt ctrl = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacySuperOther(t *testing.T) {
	enc := KeyEncoder{}
	for _, mods := range []Modifiers{ModSuper | ModShift, ModSuper | ModCtrl} {
		if got := enc.Encode(KeyEvent{Rune: 'b', Text: "B", Mods: mods}, mode.State{}); len(got) != 0 {
			t.Fatalf("super mods %v = %q", mods, got)
		}
	}
}

func TestGhosttyKeyEncodeLegacyAltUnicodeTextOnly(t *testing.T) {
	enc := KeyEncoder{}
	ev := KeyEvent{Text: "😀", Mods: ModAlt}
	if got := string(enc.Encode(ev, mode.State{})); got != "\x1b😀" {
		t.Fatalf("alt text = %q", got)
	}
}

func TestGhosttyKeyEncodeLegacyMacAlt(t *testing.T) {
	enc := KeyEncoder{}
	m := mode.State{MacosOptionAsAlt: true}
	ev := KeyEvent{Rune: 'c', Text: "≈", Physical: 'c', Mods: ModAlt}
	if got := string(enc.Encode(ev, m)); got != "\x1bc" {
		t.Fatalf("alt+x = %q", got)
	}
	ev = KeyEvent{Rune: '.', Text: ">", Physical: '.', Mods: ModAlt | ModShift}
	if got := string(enc.Encode(ev, m)); got != "\x1b>" {
		t.Fatalf("shift+alt+. = %q", got)
	}
}
