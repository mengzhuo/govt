package input

import (
	"testing"

	"github.com/mengzhuo/govt/mode"
)

func TestGhosttyLegacyLeftShiftTab(t *testing.T) {
	e := KeyEncoder{}
	if got := string(e.Encode(KeyEvent{Key: KeyTab, Mods: ModShift}, mode.State{})); got != "\x1b[Z" {
		t.Fatalf("left shift tab = %q", got)
	}
}

func TestGhosttyLegacyRightShiftTab(t *testing.T) {
	e := KeyEncoder{}
	if got := string(e.Encode(KeyEvent{Key: KeyTab, Mods: ModShift}, mode.State{})); got != "\x1b[Z" {
		t.Fatalf("right shift tab = %q", got)
	}
}

func TestGhosttyLegacyAltUnicodeOnlyUnshifted(t *testing.T) {
	e := KeyEncoder{}
	if got := string(e.Encode(KeyEvent{Rune: '界', Mods: ModAlt}, mode.State{})); got != "\x1b界" {
		t.Fatalf("unshifted = %q", got)
	}
}

func TestGhosttyLegacyAltUnicodeWithoutUnshifted(t *testing.T) {
	e := KeyEncoder{}
	if got := string(e.Encode(KeyEvent{Text: "😀", Mods: ModAlt}, mode.State{})); got != "\x1b😀" {
		t.Fatalf("text only = %q", got)
	}
}

func TestGhosttyLegacyAltDigitMacFalse(t *testing.T) {
	e := KeyEncoder{}
	ev := KeyEvent{Rune: '8', Physical: '8', Text: "[", Mods: ModAlt, ConsumedMods: ModAlt}
	if got := string(e.Encode(ev, mode.State{ModifyOtherKeys: 2})); got != "[" {
		t.Fatalf("mac digit = %q", got)
	}
}

func TestGhosttyKittyEntries(t *testing.T) {
	if len(kittyCodes) == 0 {
		t.Fatal("kitty entries empty")
	}
}

func TestGhosttyCtrlOrSuper(t *testing.T) {
	if !(ModCtrl).CtrlOrSuper() || !(ModSuper).CtrlOrSuper() {
		t.Fatal("ctrlOrSuper false")
	}
	if (ModAlt).CtrlOrSuper() {
		t.Fatal("alt is ctrlOrSuper")
	}
}
