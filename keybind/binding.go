package keybind

import (
	"errors"
	"fmt"
	"strconv"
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
	Physical string
	Unicode  rune
	CatchAll bool
}

// Trigger is one parsed key trigger.
type Trigger struct {
	Key  Key
	Mods Mods
}

// Equal reports whether two triggers are identical.
func (t Trigger) Equal(o Trigger) bool { return t.Mods == o.Mods && t.Key == o.Key }

// Flags are binding flags.
type Flags struct {
	Consumed    bool
	Performable bool
	Global      bool
	All         bool
}

// ParseAction parses a standalone action string.
func ParseAction(s string) (Action, error) {
	var b Binding
	if err := parseAction(&b, s); err != nil {
		return Action{}, err
	}
	return b.Action, nil
}

// Action is a parsed binding action.
type Action struct {
	Name string
	Text string
	Args []string
}

// ErrInvalidAction reports an unknown action name.
var ErrInvalidAction = errors.New("invalid action")

// Binding is one parsed keybinding.
type Binding struct {
	Chain   []Action
	Action  Action
	Trigger Trigger
	Flags   Flags
}

func legacyKeyName(name string) (string, bool) {
	switch name {
	case "quote":
		return "key_quote", true
	case "zero":
		return "key_0", true
	case "one":
		return "key_1", true
	}
	return "", false
}

func legacyUnicodeRune(name string) (rune, bool) {
	switch name {
	case "zero":
		return '0', true
	case "one":
		return '1', true
	}
	return 0, false
}

// ParseSingle parses one "trigger=action" binding.
func ParseSingle(s string) (Binding, error) {
	var b Binding
	eq := actionSeparator(s)
	if eq < 0 {
		return b, ErrInvalidFormat
	}
	trigger, action := s[:eq], s[eq+1:]
	if action == "" {
		return b, ErrInvalidFormat
	}
	if err := parseAction(&b, action); err != nil {
		return b, err
	}
	b.Flags.Consumed = true
	for {
		switch {
		case strings.HasPrefix(trigger, "unconsumed:"):
			b.Flags.Consumed = false
			trigger = strings.TrimPrefix(trigger, "unconsumed:")
		case strings.HasPrefix(trigger, "performable:"):
			b.Flags.Performable = true
			trigger = strings.TrimPrefix(trigger, "performable:")
		case strings.HasPrefix(trigger, "global:"):
			b.Flags.Global = true
			trigger = strings.TrimPrefix(trigger, "global:")
		case strings.HasPrefix(trigger, "all:"):
			b.Flags.All = true
			trigger = strings.TrimPrefix(trigger, "all:")
		default:
			goto prefixesDone
		}
	}
prefixesDone:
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
		case "alt", "opt", "option":
			if seenMod["alt"] {
				return b, ErrInvalidFormat
			}
			seenMod["alt"] = true
			b.Trigger.Mods |= ModAlt
		case "super", "cmd", "command":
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
			if strings.HasPrefix(part, "physical:") {
				name := strings.TrimPrefix(part, "physical:")
				legacy, ok := legacyKeyName(name)
				if !ok {
					return b, ErrInvalidFormat
				}
				b.Trigger.Key.Physical = legacy
				continue
			}
			if r, ok := legacyUnicodeRune(part); ok {
				b.Trigger.Key.Unicode = r
				continue
			}
			if legacy, ok := legacyKeyName(part); ok {
				b.Trigger.Key.Physical = legacy
				continue
			}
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
	parts := make([]string, 0, 4)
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

func parseAction(b *Binding, s string) error {
	name := s
	var args []string
	if i := strings.IndexByte(s, ':'); i >= 0 {
		name = s[:i]
		args = strings.Split(s[i+1:], ",")
	}
	switch name {
	case "ignore":
		if len(args) != 0 {
			return ErrInvalidFormat
		}
	case "text":
		b.Action = Action{Name: "text", Text: strings.Join(args, ":")}
		return nil
	case "csi", "esc", "set_surface_title", "set_tab_title":
		if len(args) != 1 || args[0] == "" {
			return ErrInvalidFormat
		}
	case "new_split":
		if len(args) > 1 {
			return ErrInvalidFormat
		}
		if len(args) == 1 {
			switch args[0] {
			case "right", "left", "up", "down", "auto":
			default:
				return ErrInvalidFormat
			}
		} else {
			args = []string{"auto"}
		}
	case "increase_font_size", "decrease_font_size", "set_font_size":
		if len(args) != 1 {
			return ErrInvalidFormat
		}
		if _, err := strconv.ParseFloat(args[0], 32); err != nil {
			return ErrInvalidFormat
		}
	case "reset_font_size":
		if len(args) != 0 {
			return ErrInvalidFormat
		}
	case "copy_to_clipboard":
		if len(args) > 1 {
			return ErrInvalidFormat
		}
		if len(args) == 0 {
			args = []string{"mixed"}
		}
		switch args[0] {
		case "mixed", "html", "plain", "text":
		default:
			return ErrInvalidFormat
		}
	case "write_screen_file":
		if len(args) < 1 || len(args) > 2 {
			return ErrInvalidFormat
		}
		if args[0] != "copy" && args[0] != "paste" {
			return ErrInvalidFormat
		}
		if len(args) == 2 && args[1] != "html" && args[1] != "plain" {
			return ErrInvalidFormat
		}
	case "new_tab", "new_window", "close_surface", "quit", "toggle_fullscreen", "unbind":
		if len(args) != 0 {
			return ErrInvalidFormat
		}
	case "jump_to_prompt":
		if len(args) != 1 {
			return ErrInvalidFormat
		}
		if _, err := strconv.Atoi(args[0]); err != nil {
			return ErrInvalidFormat
		}
	case "scroll_page_fractional":
		if len(args) != 1 {
			return ErrInvalidFormat
		}
		if _, err := strconv.ParseFloat(args[0], 32); err != nil {
			return ErrInvalidFormat
		}
	case "resize_split":
		if len(args) != 2 {
			return ErrInvalidFormat
		}
		switch args[0] {
		case "up", "down", "left", "right":
		default:
			return ErrInvalidFormat
		}
		if _, err := strconv.Atoi(args[1]); err != nil {
			return ErrInvalidFormat
		}
	default:
		return ErrInvalidAction
	}
	b.Action = Action{Name: name, Args: args}
	return nil
}

func actionSeparator(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] != '=' {
			continue
		}
		rest := s[i+1:]
		if strings.HasPrefix(rest, "text:") {
			return i
		}
		if rest == "ignore" || strings.HasPrefix(rest, "ignore:") {
			return i
		}
	}
	return strings.LastIndexByte(s, '=')
}

// Clone returns an independent copy.
func (a Action) Clone() Action {
	a.Args = append([]string(nil), a.Args...)
	return a
}

func (a Action) String() string {
	if a.Name == "text" {
		return "text:" + a.Text
	}
	if len(a.Args) == 0 {
		return a.Name
	}
	return a.Name + ":" + strings.Join(a.Args, ",")
}

func (b Binding) String() string { return fmt.Sprintf("%s=%s", b.Trigger, b.Action) }
func (t Trigger) String() string {
	if t.Mods == 0 {
		return t.Key.String()
	}
	return t.Mods.String() + "+" + t.Key.String()
}
func (k Key) String() string {
	if k.Physical != "" {
		return k.Physical
	}
	if k.CatchAll {
		return "catch_all"
	}
	return string(k.Unicode)
}
