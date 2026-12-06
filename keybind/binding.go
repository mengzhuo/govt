package keybind

import (
	"errors"
	"fmt"
	"strings"
)

// ErrInvalidFormat reports an invalid keybinding string.
var ErrInvalidFormat = errors.New("invalid keybinding format")

// Mods is a set of trigger modifiers.
type Mods uint8

const (
	ModShift Mods = 1 << iota
	ModCtrl
	ModAlt
	ModSuper
)

// Key identifies the trigger key.
type Key struct {
	Unicode  rune
	Physical string
	CatchAll bool
}

// Trigger is one parsed key trigger.
type Trigger struct {
	Mods Mods
	Key  Key
}

// Flags are binding flags.
type Flags struct {
	Consumed    bool
	Performable bool
}

// Binding is one parsed keybinding.
type Binding struct {
	Trigger Trigger
	Action  string
	Flags   Flags
}

// ParseSingle parses one "trigger=action" binding.
func ParseSingle(s string) (Binding, error) {
	var b Binding
	eq := strings.LastIndexByte(s, '=')
	if eq < 0 {
		return b, ErrInvalidFormat
	}
	trigger, action := s[:eq], s[eq+1:]
	if action == "" {
		return b, ErrInvalidFormat
	}
	b.Action = action
	b.Flags.Consumed = true
	if strings.HasPrefix(trigger, "unconsumed:") {
		b.Flags.Consumed = false
		trigger = strings.TrimPrefix(trigger, "unconsumed:")
	}
	if strings.HasPrefix(trigger, "performable:") {
		b.Flags.Performable = true
		trigger = strings.TrimPrefix(trigger, "performable:")
	}
	if trigger == "" {
		return b, ErrInvalidFormat
	}
	if trigger == "+" {
		b.Trigger.Key.Unicode = '+'
		return b, nil
	}
	if strings.HasSuffix(trigger, "++") && !strings.HasSuffix(trigger, "+++") {
		trigger = strings.TrimSuffix(trigger, "++") + "+PLUSKEY"
	}
	seenMod := map[string]bool{}
	var keySeen bool
	for _, part := range strings.Split(trigger, "+") {
		if part == "" {
			return b, ErrInvalidFormat
		}
		switch strings.ToLower(part) {
		case "shift":
			if seenMod["shift"] {
				return b, ErrInvalidFormat
			}
			seenMod["shift"] = true
			b.Trigger.Mods |= ModShift
		case "ctrl", "control":
			if seenMod["ctrl"] {
				return b, ErrInvalidFormat
			}
			seenMod["ctrl"] = true
			b.Trigger.Mods |= ModCtrl
		case "alt", "opt":
			if seenMod["alt"] {
				return b, ErrInvalidFormat
			}
			seenMod["alt"] = true
			b.Trigger.Mods |= ModAlt
		case "super", "cmd":
			if seenMod["super"] {
				return b, ErrInvalidFormat
			}
			seenMod["super"] = true
			b.Trigger.Mods |= ModSuper
		default:
			if part == "PLUSKEY" {
				if keySeen {
					return b, ErrInvalidFormat
				}
				keySeen = true
				b.Trigger.Key.Unicode = '+'
				continue
			}
			if part == "catch_all" {
				if keySeen {
					return b, ErrInvalidFormat
				}
				keySeen = true
				b.Trigger.Key.CatchAll = true
				continue
			}
			if len(part) == 4 && strings.HasPrefix(part, "Key") && part[3] >= 'A' && part[3] <= 'Z' {
				if keySeen {
					return b, ErrInvalidFormat
				}
				keySeen = true
				b.Trigger.Key.Physical = "key_" + strings.ToLower(string(part[3]))
				continue
			}
			if keySeen {
				return b, ErrInvalidFormat
			}
			keySeen = true
			if strings.HasPrefix(part, "key_") {
				if len(part) != len("key_a") {
					return b, ErrInvalidFormat
				}
				b.Trigger.Key.Physical = part
				continue
			}
			r := []rune(part)
			if len(r) != 1 {
				return b, ErrInvalidFormat
			}
			b.Trigger.Key.Unicode = r[0]
		}
	}
	if !keySeen {
		return b, ErrInvalidFormat
	}
	return b, nil
}

func (m Mods) String() string {
	var parts []string
	if m&ModShift != 0 {
		parts = append(parts, "shift")
	}
	if m&ModCtrl != 0 {
		parts = append(parts, "ctrl")
	}
	if m&ModAlt != 0 {
		parts = append(parts, "alt")
	}
	if m&ModSuper != 0 {
		parts = append(parts, "super")
	}
	return strings.Join(parts, "+")
}

func (b Binding) String() string { return fmt.Sprintf("%s=%s", b.Trigger, b.Action) }
func (t Trigger) String() string { return t.Mods.String() + "+" + t.Key.String() }
func (k Key) String() string {
	if k.Physical != "" {
		return k.Physical
	}
	if k.CatchAll {
		return "catch_all"
	}
	return string(k.Unicode)
}
