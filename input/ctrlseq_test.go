package input

import (
	"testing"

	"github.com/mengzhuo/govt/mode"
)

// Ports of the ctrlseq cases in src/input/key_encode.zig.
func TestGhosttyCtrlSeqNormalC(t *testing.T) {
	e := KeyEncoder{}
	if got := string(e.Encode(KeyEvent{Rune: 'c', Text: "c", Mods: ModCtrl}, mode.State{})); got != "\x03" {
		t.Fatalf("ctrl c = %q", got)
	}
}

func TestGhosttyCtrlSeqRightC(t *testing.T) {
	e := KeyEncoder{}
	if got := string(e.Encode(KeyEvent{Rune: 'c', Text: "c", Mods: ModCtrl}, mode.State{})); got != "\x03" {
		t.Fatalf("right ctrl = %q", got)
	}
}

func TestGhosttyCtrlSeqAltAllowed(t *testing.T) {
	e := KeyEncoder{}
	if got := string(e.Encode(KeyEvent{Rune: 'c', Text: "c", Mods: ModCtrl | ModAlt}, mode.State{})); got != "\x1b\x03" {
		t.Fatalf("alt ctrl = %q", got)
	}
}

func TestGhosttyCtrlSeqNoCtrl(t *testing.T) {
	e := KeyEncoder{}
	if got := string(e.Encode(KeyEvent{Rune: 'c', Text: "c"}, mode.State{})); got != "c" {
		t.Fatalf("no ctrl = %q", got)
	}
}

func TestGhosttyCtrlSeqShiftedNonChar(t *testing.T) {
	e := KeyEncoder{}
	if got := string(e.Encode(KeyEvent{Rune: '-', Text: "_", Mods: ModCtrl | ModShift}, mode.State{})); got != "\x1f" {
		t.Fatalf("shifted = %q", got)
	}
}

func TestGhosttyCtrlSeqCapsAscii(t *testing.T) {
	e := KeyEncoder{}
	if got := string(e.Encode(KeyEvent{Rune: 'c', Text: "C", Mods: ModCtrl | ModCapsLock}, mode.State{})); got != "\x03" {
		t.Fatalf("caps = %q", got)
	}
}

func TestGhosttyCtrlSeqShiftNoSeq(t *testing.T) {
	e := KeyEncoder{}
	for _, r := range []rune{'c', 'C'} {
		if got := e.Encode(KeyEvent{Rune: r, Text: string(r), Mods: ModCtrl | ModShift}, mode.State{}); len(got) != 0 {
			t.Fatalf("shift ctrl %c = %q", r, got)
		}
	}
}

func TestGhosttyCtrlSeqRussianC(t *testing.T) {
	e := KeyEncoder{}
	ev := KeyEvent{Rune: 'с', Text: "с", Physical: 'c', Mods: ModCtrl}
	if got := string(e.Encode(ev, mode.State{})); got != "\x03" {
		t.Fatalf("ru ctrl = %q", got)
	}
}

func TestGhosttyCtrlSeqRussianShift(t *testing.T) {
	e := KeyEncoder{}
	ev := KeyEvent{Rune: 'с', Text: "с", Physical: 'c', Mods: ModCtrl | ModShift}
	if got := e.Encode(ev, mode.State{}); len(got) != 0 {
		t.Fatalf("ru shift = %q", got)
	}
}

func TestGhosttyCtrlSeqRussianAltCtrl(t *testing.T) {
	e := KeyEncoder{}
	ev := KeyEvent{Rune: 'с', Text: "с", Physical: 'c', Mods: ModCtrl | ModAlt}
	if got := string(e.Encode(ev, mode.State{})); got != "\x1b\x03" {
		t.Fatalf("ru alt ctrl = %q", got)
	}
}
