// Package input encodes keyboard, paste, focus and mouse events as terminal
// input bytes. It does not capture host UI events.
package input

import (
	"fmt"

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
)

// KeyEvent is one key press. Set Rune for printable input and Key for special
// keys.
type KeyEvent struct {
	Key  Key
	Rune rune
	Mods Modifiers
}

// KeyEncoder encodes key events. It is stateless and safe to reuse.
type KeyEncoder struct{}

// Encode returns the bytes for one key event under modes.
func (KeyEncoder) Encode(ev KeyEvent, modes ModeState) []byte {
	if ev.Key == KeyNone {
		return encodeRune(ev.Rune, ev.Mods)
	}
	mod := xtermModifier(ev.Mods)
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
	case KeyF1, KeyF2, KeyF3, KeyF4:
		if mod != 1 {
			return tildeKey(int(ev.Key-KeyF1)+11, mod)
		}
		return []byte{0x1b, 'O', byte('P' + ev.Key - KeyF1)}
	case KeyF5, KeyF6, KeyF7, KeyF8, KeyF9, KeyF10, KeyF11, KeyF12:
		codes := map[Key]int{KeyF5: 15, KeyF6: 17, KeyF7: 18, KeyF8: 19, KeyF9: 20, KeyF10: 21, KeyF11: 23, KeyF12: 24}
		return tildeKey(codes[ev.Key], mod)
	case KeyBackspace:
		return []byte{0x7f}
	case KeyEnter:
		return []byte{'\r'}
	case KeyTab:
		if ev.Mods&ModShift != 0 {
			return []byte{0x1b, '[', 'Z'}
		}
		return []byte{'\t'}
	case KeyEscape:
		return []byte{0x1b}
	}
	return nil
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
	var out []byte
	if mods&ModAlt != 0 {
		out = append(out, 0x1b)
	}
	return append(out, string(r)...)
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

// EncodePaste returns pasted text, optionally wrapped in bracketed-paste
// markers.
func EncodePaste(text string, bracketed bool) []byte {
	if !bracketed {
		return []byte(text)
	}
	out := make([]byte, 0, len(text)+12)
	out = append(out, "\x1b[200~"...)
	out = append(out, text...)
	out = append(out, "\x1b[201~"...)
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
	if modes.MouseTracking == mode.MouseTrackingOff {
		return nil
	}
	if modes.MouseTracking == mode.MouseTrackingX10 && ev.Action != MousePress {
		return nil
	}
	button := mouseButtonCode(ev.Button)
	if ev.Action == MouseMotion {
		button += 32
	}
	button += mouseModifierBits(ev.Mods)
	x, y := ev.X+1, ev.Y+1
	if modes.SGRMouse {
		final := byte('M')
		if ev.Action == MouseRelease {
			final = 'm'
		}
		return []byte(fmt.Sprintf("\x1b[<%d;%d;%d%c", button, x, y, final))
	}
	if ev.Action == MouseRelease {
		button = 3 + mouseModifierBits(ev.Mods)
	}
	if x > 223 {
		x = 223
	}
	if y > 223 {
		y = 223
	}
	return []byte{0x1b, '[', 'M', byte(32 + button), byte(32 + x), byte(32 + y)}
}

func mouseButtonCode(b MouseButton) int {
	switch b {
	case MouseLeft:
		return 0
	case MouseMiddle:
		return 1
	case MouseRight:
		return 2
	case MouseWheelUp:
		return 64
	case MouseWheelDown:
		return 65
	default:
		return 3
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
