package input

import "strconv"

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
	return s.EncodeTo(nil)
}

// EncodeTo appends the bytes for the sequence to dst and returns the extended
// slice. Reusing dst avoids a per-event allocation.
func (s KittySequence) EncodeTo(dst []byte) []byte {
	if s.Final == 'u' || s.Final == '~' {
		return s.encodeFullTo(dst)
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
		buf := append(seqStart(dst), 0x1b, '[', '1', ';')
		buf = strconv.AppendInt(buf, int64(mods), 10)
		buf = append(buf, ':')
		buf = strconv.AppendInt(buf, int64(s.Event), 10)
		return append(buf, s.Final)
	}
	if mods > 1 {
		return csiSeq(dst, s.Final, 1, mods)
	}
	return append(dst, 0x1b, '[', s.Final)
}

func (s KittySequence) encodeFullTo(dst []byte) []byte {
	buf := append(seqStart(dst), 0x1b, '[')
	buf = strconv.AppendInt(buf, int64(s.Key), 10)
	if s.ShiftedRune != 0 {
		buf = append(buf, ':')
		buf = strconv.AppendInt(buf, int64(s.ShiftedRune), 10)
		if s.BaseRune != 0 && s.BaseRune != s.ShiftedRune {
			buf = append(buf, ':')
			buf = strconv.AppendInt(buf, int64(s.BaseRune), 10)
		}
	} else if s.BaseRune != 0 {
		buf = append(buf, ':', ':')
		buf = strconv.AppendInt(buf, int64(s.BaseRune), 10)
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
		buf = append(buf, ';')
		buf = strconv.AppendInt(buf, int64(mods), 10)
		buf = append(buf, ':')
		buf = strconv.AppendInt(buf, int64(s.Event), 10)
		emit = true
	} else if mods > 1 {
		buf = append(buf, ';')
		buf = strconv.AppendInt(buf, int64(mods), 10)
		emit = true
	}
	first := true
	for _, r := range s.Text {
		if r < 0x20 || r == 0x7f {
			continue
		}
		if !emit {
			buf = append(buf, ';')
			emit = true
		}
		if first {
			buf = append(buf, ';')
			first = false
		} else {
			buf = append(buf, ':')
		}
		buf = strconv.AppendInt(buf, int64(r), 10)
	}
	return append(buf, s.Final)
}
