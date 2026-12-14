// Package input encodes keyboard, paste, focus and mouse events as terminal
// input bytes. It does not capture host UI events.
package input

import (
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mengzhuo/govt/mode"
)

// ModeState is the read-only terminal mode subset needed by the encoders.
type ModeState = mode.State

// Modifiers describes keyboard or mouse modifiers.
type Modifiers uint8

const (
	ModShift Modifiers = 1 << iota
	ModAlt
	ModCtrl
	ModSuper
	ModNumLock
	ModCapsLock
)

// Key identifies a non-printable key.
type Key uint8

const (
	KeyNone Key = iota
	KeyUp
	KeyDown
	KeyRight
	KeyLeft
	KeyHome
	KeyEnd
	KeyInsert
	KeyDelete
	KeyPageUp
	KeyPageDown
	KeyBackspace
	KeyEnter
	KeyTab
	KeyEscape
	KeyF1
	KeyF2
	KeyF3
	KeyF4
	KeyF5
	KeyF6
	KeyF7
	KeyF8
	KeyF9
	KeyF10
	KeyF11
	KeyF12

	KeyF13
	KeyF14
	KeyF15
	KeyF16
	KeyF17
	KeyF18
	KeyF19
	KeyF20
	KeyF21
	KeyF22
	KeyF23
	KeyF24
	KeyF25

	KeyCapsLock
	KeyScrollLock
	KeyNumLock
	KeyPrintScreen
	KeyPause
	KeyMenu
	KeyNumpadEnter
	KeyNumpad1
	KeyHelp
	KeyContextMenu
	KeyShiftLeft
	KeyControlLeft
	KeyAltLeft
	KeySuperLeft
)

// KeyAction is the keyboard event phase.
type KeyAction uint8

const (
	KeyPress KeyAction = iota
	KeyRepeat
	KeyRelease
)

// KittyFlags are the Kitty keyboard protocol progressive enhancement flags.
type KittyFlags uint8

const (
	KittyDisambiguate KittyFlags = 1 << iota
	KittyReportEvents
	KittyReportAlternate
	KittyReportAll
	KittyReportText
	KittyReportAssociated
	KittySuppressAssociated
)

// KeyEvent is one keyboard event. Set Rune for printable input and Key for
// special keys. ShiftedRune and BaseRune are optional Kitty alternate keys;
// Text is the associated text reported when KittyReportText is enabled.
type KeyEvent struct {
	Text         string
	Rune         rune
	ShiftedRune  rune
	BaseRune     rune
	Unshifted    rune
	Physical     rune
	Key          Key
	Composing    bool
	Mods         Modifiers
	ConsumedMods Modifiers
	Action       KeyAction
}

// CtrlOrSuper reports whether a Ctrl or Super modifier is set.
func (m Modifiers) CtrlOrSuper() bool { return m&(ModCtrl|ModSuper) != 0 }

// KeyEncoder encodes key events. It is stateless and safe to reuse.
type KeyEncoder struct{}

// Encode returns the bytes for one key event under modes.
func (KeyEncoder) Encode(ev KeyEvent, modes ModeState) []byte {
	if ev.Composing {
		return encodeComposing(nil, ev, modes)
	}
	if ev.Key == KeyNone {
		return encodeKeyNone(nil, ev, modes)
	}
	return encodeSpecialKey(nil, ev, modes)
}

// EncodeTo appends the bytes for one key event to dst and returns the
// extended slice. Reusing dst across events avoids the per-event allocation
// of Encode. When the event produces no bytes, dst is returned unchanged.
func (KeyEncoder) EncodeTo(dst []byte, ev KeyEvent, modes ModeState) []byte {
	var out []byte
	if ev.Composing {
		out = encodeComposing(dst, ev, modes)
	} else if ev.Key == KeyNone {
		out = encodeKeyNone(dst, ev, modes)
	} else {
		out = encodeSpecialKey(dst, ev, modes)
	}
	if out == nil {
		return dst
	}
	return out
}

func encodeComposing(dst []byte, ev KeyEvent, modes ModeState) []byte {
	if modes.KittyKeyboard != 0 && (ev.Key == KeyShiftLeft || ev.Key == KeyControlLeft || ev.Key == KeyAltLeft || ev.Key == KeySuperLeft) {
		return kittySpecial(dst, ev, KittyFlags(modes.KittyKeyboard))
	}
	return nil
}

func encodeKeyNone(dst []byte, ev KeyEvent, modes ModeState) []byte {
	if ev.Action == KeyRelease && ev.Text != "" && ev.Unshifted == 0 {
		return nil
	}
	if modes.KittyKeyboard != 0 {
		flags := KittyFlags(modes.KittyKeyboard)
		if modes.MacosOptionAsAlt && ev.Mods&ModAlt != 0 {
			flags |= KittySuppressAssociated
		}
		if out, ok := kittyRune(dst, ev, flags); ok {
			return out
		}
	}
	if !modes.MacosOptionAsAlt && ev.Mods&ModAlt != 0 && ev.Physical >= '0' && ev.Physical <= '9' && printableText(ev.Text) {
		return append(dst, ev.Text...)
	}
	if modes.ModifyOtherKeys != 0 {
		if out, ok := modifyOtherKeys(dst, ev, modes.ModifyOtherKeys); ok {
			return out
		}
	}
	if ev.Action == KeyRelease {
		return nil
	}
	if ev.Mods&ModSuper != 0 {
		return nil
	}
	return encodeAltKey(dst, ev, modes)
}

func encodeAltKey(dst []byte, ev KeyEvent, modes ModeState) []byte {
	if modes.MacosOptionAsAlt && ev.Mods&ModAlt != 0 {
		if ev.Mods&ModShift != 0 && printableText(ev.Text) {
			return append(append(dst, 0x1b), ev.Text...)
		}
		if ev.Physical >= 0x20 && ev.Physical < 0x7f {
			return append(dst, 0x1b, byte(ev.Physical))
		}
	}
	if ev.Mods == ModAlt && ev.Rune == 0 && printableText(ev.Text) {
		return append(append(dst, 0x1b), ev.Text...)
	}
	return encodeKeyNoneModifiers(dst, ev, modes)
}

func ctrlShiftBlocked(ev KeyEvent) bool {
	r := ev.Rune
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

func encodeCtrlKey(dst []byte, ev KeyEvent, modes ModeState) ([]byte, bool) {
	code := ev.Rune
	if ev.Text != "" {
		if rs := []rune(ev.Text); len(rs) > 0 {
			code = rs[0]
		}
	}
	if ev.Mods&ModShift != 0 && (code == 'I' || code == 'M') {
		code = ev.Rune
	}
	if code >= 0x80 && ev.Physical == 0 {
		return csiU(dst, code, xtermModifier(ev.Mods)), true
	}
	switch code {
	case 'i', 'I', 'm', 'M', '[', '@':
		mod := xtermModifier(ev.Mods)
		if code == '@' {
			mod = 5
		}
		return csiU(dst, code, mod), true
	}
	return nil, false
}

func encodeKeyNoneModifiers(dst []byte, ev KeyEvent, modes ModeState) []byte {
	if ev.Mods&ModCtrl != 0 && ev.Mods&ModAlt == 0 {
		if out, ok := encodeCtrlKey(dst, ev, modes); ok {
			return out
		}
	}
	if ev.Mods&ModCtrl != 0 && ev.Mods&ModShift != 0 && ev.Mods&ModAlt == 0 && ctrlShiftBlocked(ev) {
		return nil
	}
	if ev.Mods&ModCtrl != 0 && ev.Mods&ModAlt == 0 && ev.Physical >= 'a' && ev.Physical <= 'z' {
		if ev.Mods&ModShift != 0 {
			return nil
		}
		return append(dst, byte(ev.Physical)&0x1f)
	}
	if ev.Mods&ModCtrl != 0 && ev.Mods&ModAlt != 0 && ev.Physical >= 'a' && ev.Physical <= 'z' {
		if ev.Mods&ModShift != 0 {
			return nil
		}
		return append(dst, 0x1b, byte(ev.Physical)&0x1f)
	}
	if ev.Text != "" && ev.Text != string(ev.Rune) && ev.Mods&(ModCtrl|ModAlt) == 0 {
		return append(dst, ev.Text...)
	}
	if ev.Rune == 0 && ev.Text != "" && ev.Mods&(ModCtrl|ModAlt) == 0 {
		return append(dst, ev.Text...)
	}
	return encodeRune(dst, effectiveRune(ev), ev.Mods)
}

func encodeSpecialKey(dst []byte, ev KeyEvent, modes ModeState) []byte {
	if out := encodeKittySpecial(dst, ev, modes); out != nil {
		return out
	}
	if ev.Action == KeyRelease {
		return nil
	}
	if out, handled := encodeTextSpecial(dst, ev); handled {
		return out
	}
	mod := xtermModifier(ev.Mods)
	if modes.ModifyOtherKeys == 2 && ev.Key == KeyBackspace && ev.Mods&(ModCtrl|ModAlt) != 0 {
		return csiSeq(dst, '~', 27, mod, 127)
	}
	if out, ok := encodeCursorKey(dst, ev, modes, mod); ok {
		return out
	}
	if out, ok := encodeFunctionKey(dst, ev, mod); ok {
		return out
	}
	if out, ok := encodeTildeSpecial(dst, ev, mod); ok {
		return out
	}
	if ev.Key == KeyBackspace {
		return encodeBackspaceKey(dst, ev, modes)
	}
	if out, ok := encodeControlKey(dst, ev, modes, mod); ok {
		return out
	}
	return nil
}

func encodeKittySpecial(dst []byte, ev KeyEvent, modes ModeState) []byte {
	if modes.KittyKeyboard == 0 {
		return nil
	}
	flags := KittyFlags(modes.KittyKeyboard)
	if modes.MacosOptionAsAlt && ev.Mods&ModAlt != 0 {
		flags |= KittySuppressAssociated
	}
	return kittySpecial(dst, ev, flags)
}

func encodeTextSpecial(dst []byte, ev KeyEvent) ([]byte, bool) {
	if ev.Text == "" || !printableText(ev.Text) {
		return nil, false
	}
	switch ev.Key {
	case KeyEnter, KeyEscape:
		return append(dst, ev.Text...), true
	case KeyBackspace:
		return nil, true
	}
	return nil, false
}

func encodeCursorKey(dst []byte, ev KeyEvent, modes ModeState, mod int) ([]byte, bool) {
	switch ev.Key {
	case KeyUp, KeyDown, KeyRight, KeyLeft:
		final := arrowFinal(ev.Key)
		if modes.ApplicationCursor && mod == 1 {
			return append(dst, 0x1b, 'O', final), true
		}
		return csiKey(dst, final, mod), true
	case KeyHome, KeyEnd:
		final := byte('H')
		if ev.Key == KeyEnd {
			final = 'F'
		}
		if modes.ApplicationCursor && mod == 1 {
			return append(dst, 0x1b, 'O', final), true
		}
		return csiKey(dst, final, mod), true
	}
	return nil, false
}

func encodeFunctionKey(dst []byte, ev KeyEvent, mod int) ([]byte, bool) {
	switch ev.Key {
	case KeyF1:
		if mod == 1 {
			return append(dst, 0x1b, 'O', 'P'), true
		}
		return csiKey(dst, 'P', mod), true
	case KeyF2:
		if mod == 1 {
			return append(dst, 0x1b, 'O', 'Q'), true
		}
		return csiKey(dst, 'Q', mod), true
	case KeyF3:
		if mod == 1 {
			return append(dst, 0x1b, 'O', 'R'), true
		}
		return tildeKey(dst, 13, mod), true
	case KeyF4:
		if mod == 1 {
			return append(dst, 0x1b, 'O', 'S'), true
		}
		return csiKey(dst, 'S', mod), true
	}
	return nil, false
}

func encodeTildeSpecial(dst []byte, ev KeyEvent, mod int) ([]byte, bool) {
	switch ev.Key {
	case KeyInsert:
		return tildeKey(dst, 2, mod), true
	case KeyDelete:
		return tildeKey(dst, 3, mod), true
	case KeyPageUp:
		return tildeKey(dst, 5, mod), true
	case KeyPageDown:
		return tildeKey(dst, 6, mod), true
	case KeyF5, KeyF6, KeyF7, KeyF8, KeyF9, KeyF10, KeyF11, KeyF12,
		KeyF13, KeyF14, KeyF15, KeyF16, KeyF17, KeyF18, KeyF19,
		KeyF20, KeyF21, KeyF22, KeyF23, KeyF24, KeyF25:
		return tildeKey(dst, functionCode(ev.Key), mod), true
	case KeyHelp:
		return tildeKey(dst, 28, mod), true
	case KeyContextMenu:
		return tildeKey(dst, 29, mod), true
	}
	return nil, false
}

func encodeBackspaceKey(dst []byte, ev KeyEvent, modes ModeState) []byte {
	b := byte(0x7f)
	if modes.BackarrowKey {
		b = 0x08
	}
	if ev.Mods&ModCtrl != 0 {
		if modes.BackarrowKey {
			b = 0x7f
		} else {
			b = 0x08
		}
	}
	if ev.Mods&ModAlt != 0 {
		return append(dst, 0x1b, b)
	}
	return append(dst, b)
}

func encodeControlKey(dst []byte, ev KeyEvent, modes ModeState, mod int) ([]byte, bool) {
	switch ev.Key {
	case KeyEnter, KeyNumpadEnter:
		return append(dst, '\r'), true
	case KeyNumpad1:
		if modes.ApplicationKeypad && !(modes.IgnoreKeypadNumLock && ev.Mods&ModNumLock == 0) {
			if mod == 1 {
				return append(dst, 0x1b, 'O', 'q'), true
			}
			return append(dst, 0x1b, 'O', byte('0'+mod), 'q'), true
		}
		if ev.Text != "" {
			return append(dst, ev.Text...), true
		}
		return append(dst, '1'), true
	case KeyTab:
		if ev.Mods&ModShift != 0 {
			return append(dst, 0x1b, '[', 'Z'), true
		}
		return append(dst, '\t'), true
	case KeyEscape:
		if ev.Mods&ModAlt != 0 && modes.ModifyOtherKeys == 2 {
			return append(dst, "\x1b[27;3;27~"...), true
		}
		if ev.Mods&ModAlt != 0 {
			return append(dst, 0x1b, 0x1b), true
		}
		return append(dst, 0x1b), true
	}
	return nil, false
}
func arrowFinal(k Key) byte {
	switch k {
	case KeyUp:
		return 'A'
	case KeyDown:
		return 'B'
	case KeyRight:
		return 'C'
	default:
		return 'D'
	}
}

func cursorFinal(k Key) (byte, bool) {
	switch k {
	case KeyUp:
		return 'A', true
	case KeyDown:
		return 'B', true
	case KeyRight:
		return 'C', true
	case KeyLeft:
		return 'D', true
	case KeyHome:
		return 'H', true
	case KeyEnd:
		return 'F', true
	}
	return 0, false
}

func functionSequence(k Key) (string, bool) {
	switch k {
	case KeyF1:
		return "\x1b[P", true
	case KeyF2:
		return "\x1b[Q", true
	case KeyF3:
		return "\x1b[R", true
	case KeyF4:
		return "\x1b[S", true
	case KeyF5:
		return "\x1b[15~", true
	case KeyF6:
		return "\x1b[17~", true
	case KeyF7:
		return "\x1b[18~", true
	case KeyF8:
		return "\x1b[19~", true
	case KeyF9:
		return "\x1b[20~", true
	case KeyF10:
		return "\x1b[21~", true
	case KeyF11:
		return "\x1b[23~", true
	case KeyF12:
		return "\x1b[24~", true
	}
	return "", false
}

func functionCode(k Key) int {
	switch k {
	case KeyF5:
		return 15
	case KeyF6:
		return 17
	case KeyF7:
		return 18
	case KeyF8:
		return 19
	case KeyF9:
		return 20
	case KeyF10:
		return 21
	case KeyF11:
		return 23
	case KeyF12:
		return 24
	case KeyF13:
		return 25
	case KeyF14:
		return 26
	case KeyF15:
		return 28
	case KeyF16:
		return 29
	case KeyF17:
		return 31
	case KeyF18:
		return 32
	case KeyF19:
		return 33
	case KeyF20:
		return 34
	case KeyF21:
		return 42
	case KeyF22:
		return 43
	case KeyF23:
		return 44
	case KeyF24:
		return 45
	case KeyF25:
		return 46
	}
	return 0
}

// kittyKeyCodes is indexed by Key; zero marks a key without a Kitty code.
var kittyKeyCodes = [...]int{
	0,                          // KeyNone
	57352, 57353, 57351, 57350, // Up, Down, Right, Left
	57356, 57357, 57348, 57349, 57354, 57355, // Home, End, Insert, Delete, PageUp, PageDown
	127, 13, 9, 27, // Backspace, Enter, Tab, Escape
	57364, 57365, 57366, 57367, 57368, 57369, 57370, 57371, // F1-F8
	57372, 57373, 57374, 57375, 57376, 57377, 57378, 57379, // F9-F16
	57380, 57381, 57382, 57383, 57384, 57385, 57386, 57387, // F17-F24
	0,                                        // KeyF25
	57358, 57359, 57360, 57361, 57362, 57363, // CapsLock .. Menu
	0, 57400, 0, 0, // NumpadEnter, Numpad1, Help, ContextMenu
	57441, 57442, 57443, 57444, // ShiftLeft, ControlLeft, AltLeft, SuperLeft
}

func kittyCode(k Key) (int, bool) {
	if int(k) >= len(kittyKeyCodes) {
		return 0, false
	}
	code := kittyKeyCodes[k]
	return code, code != 0
}

func printableText(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func kittyRune(dst []byte, ev KeyEvent, flags KittyFlags) ([]byte, bool) {
	if ev.Rune == 0 {
		return nil, false
	}
	if flags&KittyReportAll == 0 && ev.Mods&(ModCtrl|ModAlt|ModSuper) == 0 && printableText(ev.Text) {
		if ev.Action == KeyRepeat {
			return append(dst, ev.Text...), true
		}
		if ev.Action == KeyPress && flags&(KittyReportEvents|KittyReportText|KittyReportAlternate|KittyReportAssociated) == 0 {
			return append(dst, ev.Text...), true
		}
	}
	if ev.Action == KeyRepeat && flags&KittyReportEvents == 0 && ev.Text != "" {
		return append(dst, ev.Text...), true
	}
	if ev.Mods == 0 && ev.Action == KeyPress &&
		flags&(KittyReportAll|KittyReportEvents|KittyReportText|KittyReportAlternate) == 0 {
		return nil, false
	}
	return kittySequence(dst, int(ev.Rune), ev, flags), true
}

func kittySpecial(dst []byte, ev KeyEvent, flags KittyFlags) []byte {
	if ev.Key == KeyShiftLeft || ev.Key == KeyControlLeft || ev.Key == KeyAltLeft || ev.Key == KeySuperLeft {
		if flags&KittyReportAll == 0 {
			return nil
		}
	}
	if ev.Text != "" && printableText(ev.Text) {
		switch ev.Key {
		case KeyEnter:
			return append(dst, ev.Text...)
		case KeyBackspace:
			return nil
		}
	}
	if out := kittyLegacyPress(dst, ev, flags); out != nil {
		return out
	}
	if ev.Key == KeyDelete {
		return kittyDelete(dst, ev)
	}
	if ev.Action == KeyRelease && flags&KittyReportAll == 0 {
		return nil
	}
	if out := kittySimplePress(dst, ev, flags); out != nil {
		return out
	}
	code, ok := kittyCode(ev.Key)
	if !ok {
		return nil
	}
	return kittySequence(dst, code, ev, flags)
}

func kittyLegacyPress(dst []byte, ev KeyEvent, flags KittyFlags) []byte {
	if ev.Mods != 0 || ev.Action != KeyPress || flags&KittyReportAll != 0 {
		return nil
	}
	if s, ok := functionSequence(ev.Key); ok {
		return append(dst, s...)
	}
	if f, ok := cursorFinal(ev.Key); ok {
		return append(dst, '\x1b', '[', f)
	}
	return nil
}

func kittySimplePress(dst []byte, ev KeyEvent, flags KittyFlags) []byte {
	if ev.Mods != 0 || ev.Action != KeyPress || flags&KittyReportAll != 0 {
		return nil
	}
	switch ev.Key {
	case KeyEnter:
		return append(dst, '\r')
	case KeyBackspace:
		return append(dst, 0x7f)
	case KeyTab:
		return append(dst, '\t')
	}
	return nil
}

func kittyDelete(dst []byte, ev KeyEvent) []byte {
	mods := xtermModifier(ev.Mods)
	if ev.Action == KeyPress {
		if mods == 1 {
			return append(dst, "\x1b[3~"...)
		}
		return csiSeq(dst, '~', 3, mods)
	}
	buf := append(seqStart(dst), 0x1b, '[', '3', ';')
	buf = strconv.AppendInt(buf, int64(mods), 10)
	buf = append(buf, ':')
	buf = strconv.AppendInt(buf, int64(kittyAction(ev.Action)), 10)
	return append(buf, '~')
}

func kittySequence(dst []byte, code int, ev KeyEvent, flags KittyFlags) []byte {
	buf := append(seqStart(dst), 0x1b, '[')
	buf = strconv.AppendInt(buf, int64(code), 10)
	if flags&KittyReportAlternate != 0 {
		shifted, base := ev.ShiftedRune, ev.BaseRune
		if shifted == 0 && ev.Mods&ModShift != 0 {
			shifted = shiftRune(ev.Rune)
			if shifted == ev.Rune {
				shifted = 0
			}
		}
		if shifted != 0 {
			buf = append(buf, ':')
			buf = strconv.AppendInt(buf, int64(shifted), 10)
			if base != 0 && base != shifted && base != ev.Rune {
				buf = append(buf, ':')
				buf = strconv.AppendInt(buf, int64(base), 10)
			}
		} else if base != 0 {
			buf = append(buf, ':', ':')
			buf = strconv.AppendInt(buf, int64(base), 10)
		}
	}
	mods := xtermModifier(ev.Mods)
	emit := false
	if ev.Action != KeyPress {
		buf = append(buf, ';')
		buf = strconv.AppendInt(buf, int64(mods), 10)
		buf = append(buf, ':')
		buf = strconv.AppendInt(buf, int64(kittyAction(ev.Action)), 10)
		emit = true
	} else if mods > 1 {
		buf = append(buf, ';')
		buf = strconv.AppendInt(buf, int64(mods), 10)
		emit = true
	}
	if flags&(KittyReportText|KittyReportAssociated) != 0 && flags&KittySuppressAssociated == 0 && ev.Action == KeyPress && (flags&KittyReportText != 0 || ev.Mods&ModCtrl == 0) {
		text := ev.Text
		if text == "" && ev.Rune != 0 {
			text = string(effectiveRune(ev))
		}
		first := true
		for _, r := range text {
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
	}
	return append(buf, 'u')
}

func kittyAction(a KeyAction) int {
	switch a {
	case KeyRepeat:
		return 2
	case KeyRelease:
		return 3
	default:
		return 1
	}
}

func modifyOtherKeys(dst []byte, ev KeyEvent, level uint8) ([]byte, bool) {
	if level == 0 || ev.Rune == 0 || ev.Mods == 0 || ev.Action == KeyRelease {
		return nil, false
	}
	if level == 1 && ev.Mods&(ModCtrl|ModAlt) == 0 {
		return nil, false
	}
	code := ev.Rune
	if ev.Text != "" {
		if rs := []rune(ev.Text); len(rs) > 0 {
			code = rs[0]
		}
	}
	if ev.Mods&ModShift != 0 && ev.ShiftedRune != 0 {
		code = ev.ShiftedRune
	}
	return csiSeq(dst, '~', 27, xtermModifier(ev.Mods), int(code)), true
}

// effectiveRune applies an explicit shifted key, or a US-layout fallback for
// hosts that only report the unshifted physical key.
func effectiveRune(ev KeyEvent) rune {
	if ev.Mods&ModShift != 0 {
		if ev.ShiftedRune != 0 {
			return ev.ShiftedRune
		}
		return shiftRune(ev.Rune)
	}
	return ev.Rune
}

func shiftRune(r rune) rune {
	switch {
	case r >= 'a' && r <= 'z':
		return r - ('a' - 'A')
	case r >= 'A' && r <= 'Z':
		return r
	}
	if r < 0x80 {
		if i := strings.IndexByte(shiftFrom, byte(r)); i >= 0 {
			return rune(shiftTo[i])
		}
	}
	return r
}

const (
	shiftFrom = "1234567890-=[]\\;',./`"
	shiftTo   = "!@#$%^&*()_+{}|:\"<>?~"
)

func encodeRune(dst []byte, r rune, mods Modifiers) []byte {
	if r == 0 {
		return nil
	}
	if mods&ModCtrl != 0 {
		switch {
		case r >= 'a' && r <= 'z':
			r = r - 'a' + 1
		case r >= 'A' && r <= 'Z':
			r = r - 'A' + 1
		case r == ' ':
			r = 0
		default:
			r &= 0x1f
		}
	}
	if mods&ModAlt != 0 {
		dst = append(dst, 0x1b)
	}
	return utf8.AppendRune(dst, r)
}

func xtermModifier(m Modifiers) int {
	n := 1
	if m&ModShift != 0 {
		n += 1
	}
	if m&ModAlt != 0 {
		n += 2
	}
	if m&ModCtrl != 0 {
		n += 4
	}
	if m&ModSuper != 0 {
		n += 8
	}
	if m&ModCapsLock != 0 {
		n += 64
	}
	return n
}

func csiKey(dst []byte, final byte, mod int) []byte {
	if mod == 1 {
		return append(dst, 0x1b, '[', final)
	}
	return csiSeq(dst, final, 1, mod)
}

func tildeKey(dst []byte, code, mod int) []byte {
	if mod == 1 {
		return csiSeq(dst, '~', code)
	}
	return csiSeq(dst, '~', code, mod)
}

func csiU(dst []byte, code rune, mod int) []byte {
	buf := append(seqStart(dst), 0x1b, '[')
	buf = strconv.AppendInt(buf, int64(code), 10)
	buf = append(buf, ';')
	buf = strconv.AppendInt(buf, int64(mod), 10)
	return append(buf, 'u')
}

// csiSeq encodes ESC [ v1;v2;...<final>.
func csiSeq(dst []byte, final byte, vals ...int) []byte {
	buf := append(seqStart(dst), 0x1b, '[')
	for i, v := range vals {
		if i > 0 {
			buf = append(buf, ';')
		}
		buf = strconv.AppendInt(buf, int64(v), 10)
	}
	return append(buf, final)
}

// sgrMouse encodes ESC [ <code;x;y<final>.
func sgrMouse(dst []byte, code, x, y int, final byte) []byte {
	buf := append(seqStart(dst), 0x1b, '[', '<')
	buf = strconv.AppendInt(buf, int64(code), 10)
	buf = append(buf, ';')
	buf = strconv.AppendInt(buf, int64(x), 10)
	buf = append(buf, ';')
	buf = strconv.AppendInt(buf, int64(y), 10)
	return append(buf, final)
}

// seqStart gives a fresh sequence enough capacity to avoid a second growth
// while leaving caller-provided buffers untouched for reuse.
func seqStart(dst []byte) []byte {
	if dst == nil {
		return make([]byte, 0, 24)
	}
	return dst
}

// EncodePaste returns sanitized pasted text, optionally wrapped in
// bracketed-paste markers. Unsafe control bytes become spaces. In
// unbracketed mode LF is converted to CR so pasted line breaks do not submit
// the input as Enter.
func EncodePaste(text string, bracketed bool) []byte {
	safe := sanitizePaste(text, bracketed)
	if !bracketed {
		return safe
	}
	out := make([]byte, 0, len(safe)+12)
	out = append(out, "\x1b[200~"...)
	out = append(out, safe...)
	out = append(out, "\x1b[201~"...)
	return out
}

// EncodePasteTo writes the sanitized paste to w in small chunks. It returns
// an error if the writer fails or performs a short write.
func EncodePasteTo(w io.Writer, text string, bracketed bool) error {
	safe := sanitizePaste(text, bracketed)
	if bracketed {
		if err := writeAll(w, []byte("\x1b[200~")); err != nil {
			return err
		}
	}
	for len(safe) > 0 {
		n := len(safe)
		if n > 8 {
			n = 8
		}
		if err := writeAll(w, safe[:n]); err != nil {
			return err
		}
		safe = safe[n:]
	}
	if bracketed {
		return writeAll(w, []byte("\x1b[201~"))
	}
	return nil
}

func writeAll(w io.Writer, p []byte) error {
	for len(p) > 0 {
		n, err := w.Write(p)
		if err != nil {
			return err
		}
		if n <= 0 || n > len(p) {
			return errors.New("input: short paste write")
		}
		p = p[n:]
	}
	return nil
}

func sanitizePaste(text string, bracketed bool) []byte {
	out := make([]byte, 0, len(text))
	for i := 0; i < len(text); i++ {
		b := text[i]
		switch {
		case b == '\t' || b == '\r':
			out = append(out, b)
		case b == '\n':
			if bracketed {
				out = append(out, b)
			} else {
				out = append(out, '\r')
			}
		case b < 0x20 || b == 0x7f:
			out = append(out, ' ')
		default:
			out = append(out, b)
		}
	}
	return out
}

// EncodeFocus returns a focus-in or focus-out report.
func EncodeFocus(gained bool) []byte {
	if gained {
		return []byte("\x1b[I")
	}
	return []byte("\x1b[O")
}

// MouseButton identifies a mouse button or wheel direction.
type MouseButton uint8

const (
	MouseLeft MouseButton = iota
	MouseMiddle
	MouseRight
	MouseNone
	MouseWheelUp
	MouseWheelDown
	MouseFour
	MouseFive
	MouseSix
	MouseSeven
	MouseEight
	MouseNine
)

// MouseAction is the mouse event phase.
type MouseAction uint8

const (
	MousePress MouseAction = iota
	MouseRelease
	MouseMotion
)

// MouseEvent is one mouse event. X and Y are zero-based cell coordinates.
type MouseEvent struct {
	X, Y   int
	Button MouseButton
	Action MouseAction
	Mods   Modifiers
}

// MouseEncoder encodes mouse events. It is stateless and safe to reuse.
type MouseEncoder struct{}

// Encode returns the bytes for one mouse event under modes.
func (MouseEncoder) Encode(ev MouseEvent, modes ModeState) []byte {
	return mouseEncode(nil, ev, modes)
}

// EncodeTo appends the bytes for one mouse event to dst and returns the
// extended slice. When the event produces no bytes, dst is returned unchanged.
func (MouseEncoder) EncodeTo(dst []byte, ev MouseEvent, modes ModeState) []byte {
	out := mouseEncode(dst, ev, modes)
	if out == nil {
		return dst
	}
	return out
}

func mouseEncode(dst []byte, ev MouseEvent, modes ModeState) []byte {
	if !mouseShouldReport(ev, modes) {
		return nil
	}
	code, ok := mouseButtonCode(ev.Button)
	if !ok {
		return nil
	}
	legacy := ev.Action == MouseRelease && !modes.SGRMouse
	if legacy {
		code = 3
	}
	if modes.MouseTracking != mode.MouseTrackingX10 {
		code += mouseModifierBits(ev.Mods)
	}
	if ev.Action == MouseMotion {
		code += 32
	}
	x, y := ev.X+1, ev.Y+1
	if modes.SGRMouse {
		final := byte('M')
		if ev.Action == MouseRelease {
			final = 'm'
		}
		return sgrMouse(dst, code, x, y, final)
	}
	if modes.URXVTMouse {
		return csiSeq(dst, 'M', 32+code, x, y)
	}
	if modes.UTF8Mouse {
		out := append(seqStart(dst), 0x1b, '[', 'M')
		out = utf8.AppendRune(out, rune(32+code))
		out = utf8.AppendRune(out, rune(ev.X+33))
		out = utf8.AppendRune(out, rune(ev.Y+33))
		return out
	}
	if ev.X > 222 || ev.Y > 222 {
		return nil
	}
	return append(dst, 0x1b, '[', 'M', byte(32+code), byte(32+x), byte(32+y))
}

// EncodeWith encodes one event with renderer geometry, pressed-button state and
// motion deduplication. Encode is the mode-only convenience wrapper.
func (MouseEncoder) EncodeWith(ev MouseEvent, modes ModeState, opts MouseOptions) []byte {
	return mouseEncodeWith(nil, ev, modes, opts)
}

// EncodeWithTo appends the geometry-aware encoding to dst and returns the
// extended slice. When the event produces no bytes, dst is returned unchanged.
func (MouseEncoder) EncodeWithTo(dst []byte, ev MouseEvent, modes ModeState, opts MouseOptions) []byte {
	out := mouseEncodeWith(dst, ev, modes, opts)
	if out == nil {
		return dst
	}
	return out
}

func mouseEncodeWith(dst []byte, ev MouseEvent, modes ModeState, opts MouseOptions) []byte {
	if !mouseShouldReport(ev, modes) {
		return nil
	}
	format, x, y, ok := mouseGeometry(ev, modes, opts)
	if !ok {
		return nil
	}
	code, ok := mouseButtonCode(ev.Button)
	if !ok {
		return nil
	}
	if format == MouseFormatSGR {
		if ev.Action == MouseRelease {
			code = mouseReleaseCode(ev.Button, code)
		}
	} else {
		code = mouseButtonCodeLegacy(ev, code)
	}
	code = mouseEventCode(code, ev, modes)
	out := mouseFormatBytes(dst, ev, modes, opts, format, code, x, y)
	if out != nil && opts.LastCell != nil {
		opts.LastCell.X, opts.LastCell.Y, opts.LastCell.Valid = x, y, true
	}
	return out
}

func mouseGeometry(ev MouseEvent, modes ModeState, opts MouseOptions) (format MouseFormat, x, y int, ok bool) {
	format = opts.Format
	if format == MouseFormatDefault {
		if modes.SGRMouse {
			format = MouseFormatSGR
		} else {
			format = MouseFormatLegacy
		}
	}
	if format == MouseFormatSGRPixels {
		format = MouseFormatSGR
	}
	x, y, inside := opts.Geometry.cell(ev)
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if !inside && ev.Action == MouseMotion && !opts.AnyButtonPressed {
		return 0, 0, 0, false
	}
	if ev.Action == MouseMotion && opts.Format != MouseFormatSGRPixels && opts.LastCell != nil && opts.LastCell.Valid && opts.LastCell.X == x && opts.LastCell.Y == y {
		return 0, 0, 0, false
	}
	return format, x, y, true
}

func mouseEventCode(code int, ev MouseEvent, modes ModeState) int {
	if modes.MouseTracking != mode.MouseTrackingX10 {
		code += mouseModifierBits(ev.Mods)
	}
	if ev.Action == MouseMotion {
		code += 32
	}
	return code
}

func mouseFormatBytes(dst []byte, ev MouseEvent, modes ModeState, opts MouseOptions, format MouseFormat, code, x, y int) []byte {
	if format == MouseFormatSGR {
		final := byte('M')
		if ev.Action == MouseRelease {
			final = 'm'
		}
		if opts.Format == MouseFormatSGRPixels {
			return sgrMouse(dst, code, ev.X, ev.Y, final)
		}
		return sgrMouse(dst, code, x+1, y+1, final)
	}
	return encodeLegacyMouse(dst, ev, code, x, y, modes)
}

func mouseReleaseCode(b MouseButton, code int) int {
	if _, ok := mouseButtonCode(b); ok {
		return code
	}
	return 3
}

func mouseButtonCodeLegacy(ev MouseEvent, code int) int {
	if ev.Action == MouseRelease && ev.Mods&ModShift == 0 {
		return 3
	}
	return code
}

func encodeLegacyMouse(dst []byte, ev MouseEvent, code, x, y int, modes ModeState) []byte {
	if modes.URXVTMouse {
		return csiSeq(dst, 'M', 32+code, x+1, y+1)
	}
	if modes.UTF8Mouse {
		out := append(seqStart(dst), 0x1b, '[', 'M')
		out = utf8.AppendRune(out, rune(32+code))
		out = utf8.AppendRune(out, rune(x+33))
		out = utf8.AppendRune(out, rune(y+33))
		return out
	}
	if x > 222 || y > 222 {
		return nil
	}
	return append(dst, 0x1b, '[', 'M', byte(32+code), byte(32+x+1), byte(32+y+1))
}

func mouseShouldReport(ev MouseEvent, modes ModeState) bool {
	switch modes.MouseTracking {
	case mode.MouseTrackingX10:
		return ev.Action == MousePress && (ev.Button == MouseLeft || ev.Button == MouseMiddle || ev.Button == MouseRight)
	case mode.MouseTrackingButton:
		return ev.Action != MouseMotion
	case mode.MouseTrackingDrag:
		return ev.Button != MouseNone
	case mode.MouseTrackingAny:
		return true
	default:
		return false
	}
}

func mouseButtonCode(b MouseButton) (int, bool) {
	switch b {
	case MouseLeft:
		return 0, true
	case MouseMiddle:
		return 1, true
	case MouseRight:
		return 2, true
	case MouseNone:
		return 3, true
	case MouseWheelUp, MouseFour:
		return 64, true
	case MouseWheelDown, MouseFive:
		return 65, true
	case MouseSix:
		return 66, true
	case MouseSeven:
		return 67, true
	case MouseEight:
		return 128, true
	case MouseNine:
		return 129, true
	default:
		return 0, false
	}
}

func mouseModifierBits(m Modifiers) int {
	n := 0
	if m&ModShift != 0 {
		n += 4
	}
	if m&ModAlt != 0 {
		n += 8
	}
	if m&ModCtrl != 0 {
		n += 16
	}
	return n
}
