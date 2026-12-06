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
