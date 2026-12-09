package input

import (
	"fmt"
	"strconv"
	"strings"
)

// KittySequence is the low-level Kitty keyboard protocol sequence builder.
type KittyEvent uint8

const (
	KittyEventNone KittyEvent = iota
	KittyEventPress
	KittyEventRepeat
	KittyEventRelease
)

type KittySequence struct {
	Text        string
	Key         int
	ShiftedRune rune
	BaseRune    rune
	Final       byte
	Mods        Modifiers
	Event       KittyEvent
}

// Encode returns the bytes for the sequence.
func (s KittySequence) Encode() []byte {
	if s.Final == 'u' || s.Final == '~' {
		return s.encodeFull()
	}
	mods := 1
	if s.Mods&ModShift != 0 {
		mods += 1
	}
	if s.Mods&ModAlt != 0 {
		mods += 2
	}
	if s.Mods&ModCtrl != 0 {
		mods += 4
	}
	if s.Mods&ModSuper != 0 {
		mods += 8
	}
	if s.Mods&ModCapsLock != 0 {
		mods += 64
	}
	if s.Event != KittyEventNone {
		return []byte(fmt.Sprintf("\x1b[1;%d:%d%c", mods, int(s.Event), s.Final))
	}
	if mods > 1 {
		return []byte(fmt.Sprintf("\x1b[1;%d%c", mods, s.Final))
	}
	return []byte{0x1b, '[', s.Final}
}

func (s KittySequence) encodeFull() []byte {
	params := strconv.Itoa(s.Key)
	if s.ShiftedRune != 0 {
		params += ":" + strconv.Itoa(int(s.ShiftedRune))
		if s.BaseRune != 0 && s.BaseRune != s.ShiftedRune {
			params += ":" + strconv.Itoa(int(s.BaseRune))
		}
	} else if s.BaseRune != 0 {
		params += "::" + strconv.Itoa(int(s.BaseRune))
	}
	mods := 1
	if s.Mods&ModShift != 0 {
		mods += 1
	}
	if s.Mods&ModAlt != 0 {
		mods += 2
	}
	if s.Mods&ModCtrl != 0 {
		mods += 4
	}
	if s.Mods&ModSuper != 0 {
		mods += 8
	}
	if s.Mods&ModCapsLock != 0 {
		mods += 64
	}
	emit := false
	if s.Event != KittyEventNone {
		params += fmt.Sprintf(";%d:%d", mods, int(s.Event))
		emit = true
	} else if mods > 1 {
		params += fmt.Sprintf(";%d", mods)
		emit = true
	}
	cps := make([]string, 0, len(s.Text))
	for _, r := range s.Text {
		if r < 0x20 || r == 0x7f {
			continue
		}
		cps = append(cps, strconv.Itoa(int(r)))
	}
	if len(cps) > 0 {
		if !emit {
			params += ";"
		}
		params += ";" + strings.Join(cps, ":")
	}
	return []byte("\x1b[" + params + string(s.Final))
}
