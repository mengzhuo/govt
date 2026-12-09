// Package input encodes keyboard, paste, focus and mouse events as terminal
// input bytes. It does not capture host UI events.
package input

import (
	"errors"
	"fmt"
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
		if modes.KittyKeyboard != 0 && (ev.Key == KeyShiftLeft || ev.Key == KeyControlLeft || ev.Key == KeyAltLeft || ev.Key == KeySuperLeft) {
			return kittySpecial(ev, KittyFlags(modes.KittyKeyboard))
		}
		return nil
	}
	if ev.Key == KeyNone {
		if ev.Action == KeyRelease && ev.Text != "" && ev.Unshifted == 0 {
			return nil
		}
		if modes.KittyKeyboard != 0 {
			flags := KittyFlags(modes.KittyKeyboard)
			if modes.MacosOptionAsAlt && ev.Mods&ModAlt != 0 {
				flags |= KittySuppressAssociated
			}
			if out, ok := kittyRune(ev, flags); ok {
				return out
			}
		}
		if !modes.MacosOptionAsAlt && ev.Mods&ModAlt != 0 && ev.Physical >= '0' && ev.Physical <= '9' && printableText(ev.Text) {
			return []byte(ev.Text)
		}
		if modes.ModifyOtherKeys != 0 {
			if out, ok := modifyOtherKeys(ev, modes.ModifyOtherKeys); ok {
				return out
			}
		}
		if ev.Action == KeyRelease {
			return nil
		}
		if ev.Mods&ModSuper != 0 {
			return nil
		}
		if !modes.MacosOptionAsAlt && ev.Mods&ModAlt != 0 && ev.Physical >= '0' && ev.Physical <= '9' && printableText(ev.Text) {
			return []byte(ev.Text)
		}
		if modes.MacosOptionAsAlt && ev.Mods&ModAlt != 0 {
			if ev.Mods&ModShift != 0 && printableText(ev.Text) {
				return append([]byte{0x1b}, ev.Text...)
			}
			if ev.Physical >= 0x20 && ev.Physical < 0x7f {
				return []byte{0x1b, byte(ev.Physical)}
			}
		}
		if ev.Mods == ModAlt && ev.Rune == 0 && printableText(ev.Text) {
			return append([]byte{0x1b}, ev.Text...)
		}
		if ev.Mods&ModCtrl != 0 && ev.Mods&ModAlt == 0 {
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
				return []byte(fmt.Sprintf("\x1b[%d;%du", code, xtermModifier(ev.Mods)))
			}
			switch code {
			case 'i', 'I', 'm', 'M', '[', '@':
				mod := xtermModifier(ev.Mods)
				if code == '@' {
					mod = 5
				}
				return []byte(fmt.Sprintf("\x1b[%d;%du", code, mod))
			}
		}
		if ev.Mods&ModCtrl != 0 && ev.Mods&ModShift != 0 && ev.Mods&ModAlt == 0 {
			r := ev.Rune
			if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
				return nil
			}
		}
		if ev.Mods&ModCtrl != 0 && ev.Mods&ModAlt == 0 && ev.Physical >= 'a' && ev.Physical <= 'z' {
			if ev.Mods&ModShift != 0 {
				return nil
			}
			return []byte{byte(ev.Physical) & 0x1f}
		}
		if ev.Mods&ModCtrl != 0 && ev.Mods&ModAlt != 0 && ev.Physical >= 'a' && ev.Physical <= 'z' {
			if ev.Mods&ModShift != 0 {
				return nil
			}
			return []byte{0x1b, byte(ev.Physical) & 0x1f}
		}
		if ev.Text != "" && ev.Text != string(ev.Rune) && ev.Mods&(ModCtrl|ModAlt) == 0 {
			return []byte(ev.Text)
		}
		if ev.Rune == 0 && ev.Text != "" && ev.Mods&(ModCtrl|ModAlt) == 0 {
			return []byte(ev.Text)
		}
		return encodeRune(effectiveRune(ev), ev.Mods)
	}
	if modes.KittyKeyboard != 0 {
		flags := KittyFlags(modes.KittyKeyboard)
		if modes.MacosOptionAsAlt && ev.Mods&ModAlt != 0 {
			flags |= KittySuppressAssociated
		}
		if out := kittySpecial(ev, flags); out != nil {
			return out
		}
	}
	if ev.Action == KeyRelease {
		return nil
	}
	if ev.Text != "" && printableText(ev.Text) {
		switch ev.Key {
		case KeyEnter, KeyEscape:
			return []byte(ev.Text)
		case KeyBackspace:
			return nil
		}
	}
	mod := xtermModifier(ev.Mods)
	if modes.ModifyOtherKeys == 2 && ev.Key == KeyBackspace && ev.Mods&(ModCtrl|ModAlt) != 0 {
		return []byte(fmt.Sprintf("\x1b[27;%d;127~", mod))
	}
	switch ev.Key {
	case KeyUp, KeyDown, KeyRight, KeyLeft:
		final := map[Key]byte{KeyUp: 'A', KeyDown: 'B', KeyRight: 'C', KeyLeft: 'D'}[ev.Key]
		if modes.ApplicationCursor && mod == 1 {
			return []byte{0x1b, 'O', final}
		}
		return csiKey(final, mod)
	case KeyHome, KeyEnd:
		final := byte('H')
		if ev.Key == KeyEnd {
			final = 'F'
		}
		if modes.ApplicationCursor && mod == 1 {
			return []byte{0x1b, 'O', final}
		}
		return csiKey(final, mod)
	case KeyInsert:
		return tildeKey(2, mod)
	case KeyDelete:
		return tildeKey(3, mod)
	case KeyPageUp:
		return tildeKey(5, mod)
	case KeyPageDown:
		return tildeKey(6, mod)
	case KeyF1:
		if mod == 1 {
			return []byte{0x1b, 'O', 'P'}
		}
		return csiKey('P', mod)
	case KeyF2:
		if mod == 1 {
			return []byte{0x1b, 'O', 'Q'}
		}
		return csiKey('Q', mod)
	case KeyF3:
		if mod == 1 {
			return []byte{0x1b, 'O', 'R'}
		}
		return tildeKey(13, mod)
	case KeyF4:
		if mod == 1 {
			return []byte{0x1b, 'O', 'S'}
		}
		return csiKey('S', mod)
	case KeyF5, KeyF6, KeyF7, KeyF8, KeyF9, KeyF10, KeyF11, KeyF12:
		codes := map[Key]int{KeyF5: 15, KeyF6: 17, KeyF7: 18, KeyF8: 19, KeyF9: 20, KeyF10: 21, KeyF11: 23, KeyF12: 24}
		return tildeKey(codes[ev.Key], mod)
	case KeyF13, KeyF14, KeyF15, KeyF16, KeyF17, KeyF18, KeyF19, KeyF20, KeyF21, KeyF22, KeyF23, KeyF24, KeyF25:
		codes := map[Key]int{KeyF13: 25, KeyF14: 26, KeyF15: 28, KeyF16: 29, KeyF17: 31, KeyF18: 32, KeyF19: 33, KeyF20: 34, KeyF21: 42, KeyF22: 43, KeyF23: 44, KeyF24: 45, KeyF25: 46}
		return tildeKey(codes[ev.Key], mod)
	case KeyBackspace:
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
			return []byte{0x1b, b}
		}
		return []byte{b}
	case KeyEnter:
		return []byte{'\r'}
	case KeyNumpadEnter:
		return []byte{'\r'}
	case KeyHelp:
		return tildeKey(28, mod)
	case KeyContextMenu:
		return tildeKey(29, mod)
	case KeyNumpad1:
		if modes.ApplicationKeypad && !(modes.IgnoreKeypadNumLock && ev.Mods&ModNumLock == 0) {
			if mod == 1 {
				return []byte{0x1b, 'O', 'q'}
			}
			return []byte{0x1b, 'O', byte('0' + mod), 'q'}
		}
		if ev.Text != "" {
			return []byte(ev.Text)
		}
		return []byte{'1'}
	case KeyTab:
		if ev.Mods&ModShift != 0 {
			return []byte{0x1b, '[', 'Z'}
		}
		return []byte{'\t'}
	case KeyEscape:
		if ev.Mods&ModAlt != 0 && modes.ModifyOtherKeys == 2 {
			return []byte("\x1b[27;3;27~")
		}
		if ev.Mods&ModAlt != 0 {
			return []byte{0x1b, 0x1b}
		}
		return []byte{0x1b}
	}
	return nil
}

var kittyCodes = map[Key]int{
	KeyEscape:      27,
	KeyEnter:       13,
	KeyTab:         9,
	KeyBackspace:   127,
	KeyInsert:      57348,
	KeyDelete:      57349,
	KeyLeft:        57350,
	KeyRight:       57351,
	KeyUp:          57352,
	KeyDown:        57353,
	KeyPageUp:      57354,
	KeyPageDown:    57355,
	KeyHome:        57356,
	KeyEnd:         57357,
	KeyCapsLock:    57358,
	KeyNumpad1:     57400,
	KeyShiftLeft:   57441,
	KeyControlLeft: 57442,
	KeyAltLeft:     57443,
	KeySuperLeft:   57444,
	KeyScrollLock:  57359,
	KeyNumLock:     57360,
	KeyPrintScreen: 57361,
	KeyPause:       57362,
	KeyMenu:        57363,
	KeyF1:          57364,
	KeyF2:          57365,
	KeyF3:          57366,
	KeyF4:          57367,
	KeyF5:          57368,
	KeyF6:          57369,
	KeyF7:          57370,
	KeyF8:          57371,
	KeyF9:          57372,
	KeyF10:         57373,
	KeyF11:         57374,
	KeyF12:         57375,
	KeyF13:         57376,
	KeyF14:         57377,
	KeyF15:         57378,
	KeyF16:         57379,
	KeyF17:         57380,
	KeyF18:         57381,
	KeyF19:         57382,
	KeyF20:         57383,
	KeyF21:         57384,
	KeyF22:         57385,
	KeyF23:         57386,
	KeyF24:         57387,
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

func kittyRune(ev KeyEvent, flags KittyFlags) ([]byte, bool) {
	if ev.Rune == 0 {
		return nil, false
	}
	if flags&KittyReportAll == 0 && ev.Mods&(ModCtrl|ModAlt|ModSuper) == 0 && printableText(ev.Text) {
		if ev.Action == KeyRepeat {
			return []byte(ev.Text), true
		}
		if ev.Action == KeyPress && flags&(KittyReportEvents|KittyReportText|KittyReportAlternate|KittyReportAssociated) == 0 {
			return []byte(ev.Text), true
		}
	}
	if ev.Action == KeyRepeat && flags&KittyReportEvents == 0 && ev.Text != "" {
		return []byte(ev.Text), true
	}
	if ev.Mods == 0 && ev.Action == KeyPress &&
		flags&(KittyReportAll|KittyReportEvents|KittyReportText|KittyReportAlternate) == 0 {
		return nil, false
	}
	return kittySequence(int(ev.Rune), ev, flags), true
}

func kittySpecial(ev KeyEvent, flags KittyFlags) []byte {
	if ev.Key == KeyShiftLeft || ev.Key == KeyControlLeft || ev.Key == KeyAltLeft || ev.Key == KeySuperLeft {
		if flags&KittyReportAll == 0 {
			return nil
		}
	}
	if ev.Text != "" && printableText(ev.Text) {
		switch ev.Key {
		case KeyEnter:
			return []byte(ev.Text)
		case KeyBackspace:
			return nil
		}
	}
	if ev.Mods == 0 && ev.Action == KeyPress && flags&KittyReportAll == 0 {
		fn := map[Key]string{KeyF1: "\x1b[P", KeyF2: "\x1b[Q", KeyF3: "\x1b[R", KeyF4: "\x1b[S", KeyF5: "\x1b[15~", KeyF6: "\x1b[17~", KeyF7: "\x1b[18~", KeyF8: "\x1b[19~", KeyF9: "\x1b[20~", KeyF10: "\x1b[21~", KeyF11: "\x1b[23~", KeyF12: "\x1b[24~"}
		if s, ok := fn[ev.Key]; ok {
			return []byte(s)
		}
		finals := map[Key]byte{KeyUp: 'A', KeyDown: 'B', KeyRight: 'C', KeyLeft: 'D', KeyHome: 'H', KeyEnd: 'F'}
		if f, ok := finals[ev.Key]; ok {
			return []byte{'\x1b', '[', f}
		}
	}
	if ev.Key == KeyDelete {
		mods := xtermModifier(ev.Mods)
		if ev.Action == KeyPress {
			if mods == 1 {
				return []byte("\x1b[3~")
			}
			return []byte(fmt.Sprintf("\x1b[3;%d~", mods))
		}
		return []byte(fmt.Sprintf("\x1b[3;%d:%d~", mods, kittyAction(ev.Action)))
	}
	if ev.Action == KeyRelease && flags&KittyReportAll == 0 {
		return nil
	}
	if ev.Mods == 0 && ev.Action == KeyPress && flags&KittyReportAll == 0 {
		switch ev.Key {
		case KeyEnter:
			return []byte("\r")
		case KeyBackspace:
			return []byte("\x7f")
		case KeyTab:
			return []byte("\t")
		}
	}
	code, ok := kittyCodes[ev.Key]
	if !ok {
		return nil
	}
	return kittySequence(code, ev, flags)
}

func kittySequence(code int, ev KeyEvent, flags KittyFlags) []byte {
	params := fmt.Sprintf("%d", code)
	if flags&KittyReportAlternate != 0 {
		shifted, base := ev.ShiftedRune, ev.BaseRune
		if shifted == 0 && ev.Mods&ModShift != 0 {
			shifted = shiftRune(ev.Rune)
			if shifted == ev.Rune {
				shifted = 0
			}
		}
		if shifted != 0 {
			params += fmt.Sprintf(":%d", shifted)
			if base != 0 && base != shifted && base != ev.Rune {
				params += fmt.Sprintf(":%d", base)
			}
		} else if base != 0 {
			params += fmt.Sprintf("::%d", base)
		}
	}
	mods := xtermModifier(ev.Mods)
	emit := false
	if ev.Action != KeyPress {
		params += fmt.Sprintf(";%d:%d", mods, kittyAction(ev.Action))
		emit = true
	} else if mods > 1 {
		params += fmt.Sprintf(";%d", mods)
		emit = true
	}
	if flags&(KittyReportText|KittyReportAssociated) != 0 && flags&KittySuppressAssociated == 0 && ev.Action == KeyPress && (flags&KittyReportText != 0 || ev.Mods&ModCtrl == 0) {
		text := ev.Text
		if text == "" && ev.Rune != 0 {
			text = string(effectiveRune(ev))
		}
		cps := make([]string, 0, len(text))
		for _, r := range text {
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
	}
	return []byte("\x1b[" + params + "u")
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

func modifyOtherKeys(ev KeyEvent, level uint8) ([]byte, bool) {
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
	return []byte(fmt.Sprintf("\x1b[27;%d;%d~", xtermModifier(ev.Mods), code)), true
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
	switch r {
	case '1':
		return '!'
	case '2':
		return '@'
	case '3':
		return '#'
	case '4':
		return '$'
	case '5':
		return '%'
	case '6':
		return '^'
	case '7':
		return '&'
	case '8':
		return '*'
	case '9':
		return '('
	case '0':
		return ')'
	case '-':
		return '_'
	case '=':
		return '+'
	case '[':
		return '{'
	case ']':
		return '}'
	case '\\':
		return '|'
	case ';':
		return ':'
	case '\'':
		return '"'
	case ',':
		return '<'
	case '.':
		return '>'
	case '/':
		return '?'
	case '`':
		return '~'
	}
	return r
}

func encodeRune(r rune, mods Modifiers) []byte {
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
	out := make([]byte, 0, 1+utf8.UTFMax)
	if mods&ModAlt != 0 {
		out = append(out, 0x1b)
	}
	return utf8.AppendRune(out, r)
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

func csiKey(final byte, mod int) []byte {
	if mod == 1 {
		return []byte{0x1b, '[', final}
	}
	return []byte(fmt.Sprintf("\x1b[1;%d%c", mod, final))
}

func tildeKey(code, mod int) []byte {
	if mod == 1 {
		return []byte(fmt.Sprintf("\x1b[%d~", code))
	}
	return []byte(fmt.Sprintf("\x1b[%d;%d~", code, mod))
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
		return []byte(fmt.Sprintf("\x1b[<%d;%d;%d%c", code, x, y, final))
	}
	if modes.URXVTMouse {
		return []byte(fmt.Sprintf("\x1b[%d;%d;%dM", 32+code, x, y))
	}
	if modes.UTF8Mouse {
		out := []byte("\x1b[M")
		out = utf8.AppendRune(out, rune(32+code))
		out = utf8.AppendRune(out, rune(ev.X+33))
		out = utf8.AppendRune(out, rune(ev.Y+33))
		return out
	}
	if ev.X > 222 || ev.Y > 222 {
		return nil
	}
	return []byte{0x1b, '[', 'M', byte(32 + code), byte(32 + x), byte(32 + y)}
}

// EncodeWith encodes one event with renderer geometry, pressed-button state and
// motion deduplication. Encode is the mode-only convenience wrapper.
func (MouseEncoder) EncodeWith(ev MouseEvent, modes ModeState, opts MouseOptions) []byte {
	if !mouseShouldReport(ev, modes) {
		return nil
	}
	format := opts.Format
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
		return nil
	}
	if ev.Action == MouseMotion && opts.Format != MouseFormatSGRPixels && opts.LastCell != nil && opts.LastCell.Valid && opts.LastCell.X == x && opts.LastCell.Y == y {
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
	if modes.MouseTracking != mode.MouseTrackingX10 {
		code += mouseModifierBits(ev.Mods)
	}
	if ev.Action == MouseMotion {
		code += 32
	}
	var out []byte
	switch format {
	case MouseFormatSGR:
		final := byte('M')
		if ev.Action == MouseRelease {
			final = 'm'
		}
		if opts.Format == MouseFormatSGRPixels {
			out = []byte(fmt.Sprintf("\x1b[<%d;%d;%d%c", code, ev.X, ev.Y, final))
		} else {
			out = []byte(fmt.Sprintf("\x1b[<%d;%d;%d%c", code, x+1, y+1, final))
		}
	default:
		out = encodeLegacyMouse(ev, code, x, y, modes)
	}
	if out != nil && opts.LastCell != nil {
		opts.LastCell.X, opts.LastCell.Y, opts.LastCell.Valid = x, y, true
	}
	return out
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

func encodeLegacyMouse(ev MouseEvent, code, x, y int, modes ModeState) []byte {
	if modes.URXVTMouse {
		return []byte(fmt.Sprintf("\x1b[%d;%d;%dM", 32+code, x+1, y+1))
	}
	if modes.UTF8Mouse {
		out := []byte("\x1b[M")
		out = utf8.AppendRune(out, rune(32+code))
		out = utf8.AppendRune(out, rune(x+33))
		out = utf8.AppendRune(out, rune(y+33))
		return out
	}
	if x > 222 || y > 222 {
		return nil
	}
	return []byte{0x1b, '[', 'M', byte(32 + code), byte(32 + x + 1), byte(32 + y + 1)}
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
