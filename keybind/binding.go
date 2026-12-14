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
	trigger = stripTriggerFlags(trigger, &b.Flags)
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
		if handled, err := applyTriggerModifier(part, &b.Trigger.Mods, seenMod); handled {
			if err != nil {
				return b, err
			}
			continue
		}
		if err := setTriggerKey(part, &b.Trigger.Key, &keySeen); err != nil {
			return b, err
		}
	}
	if !keySeen {
		return b, ErrInvalidFormat
	}
	return b, nil
}

func stripTriggerFlags(trigger string, flags *Flags) string {
	flags.Consumed = true
	for {
		switch {
		case strings.HasPrefix(trigger, "unconsumed:"):
			flags.Consumed = false
			trigger = strings.TrimPrefix(trigger, "unconsumed:")
		case strings.HasPrefix(trigger, "performable:"):
			flags.Performable = true
			trigger = strings.TrimPrefix(trigger, "performable:")
		case strings.HasPrefix(trigger, "global:"):
			flags.Global = true
			trigger = strings.TrimPrefix(trigger, "global:")
		case strings.HasPrefix(trigger, "all:"):
			flags.All = true
			trigger = strings.TrimPrefix(trigger, "all:")
		default:
			return trigger
		}
	}
}

func applyTriggerModifier(part string, mods *Mods, seen map[string]bool) (bool, error) {
	var name string
	var mod Mods
	switch strings.ToLower(part) {
	case "shift":
		name, mod = "shift", ModShift
	case "ctrl", "control":
		name, mod = "ctrl", ModCtrl
	case "alt", "opt", "option":
		name, mod = "alt", ModAlt
	case "super", "cmd", "command":
		name, mod = "super", ModSuper
	default:
		return false, nil
	}
	if seen[name] {
		return true, ErrInvalidFormat
	}
	seen[name] = true
	*mods |= mod
	return true, nil
}

func setTriggerKey(part string, key *Key, keySeen *bool) error {
	if *keySeen {
		return ErrInvalidFormat
	}
	*keySeen = true
	if part == "PLUSKEY" {
		key.Unicode = '+'
		return nil
	}
	if part == "catch_all" {
		key.CatchAll = true
		return nil
	}
	if len(part) == 4 && strings.HasPrefix(part, "Key") && part[3] >= 'A' && part[3] <= 'Z' {
		key.Physical = "key_" + strings.ToLower(string(part[3]))
		return nil
	}
	return setTriggerKeyName(part, key)
}

func setTriggerKeyName(part string, key *Key) error {
	if strings.HasPrefix(part, "physical:") {
		legacy, ok := legacyKeyName(strings.TrimPrefix(part, "physical:"))
		if !ok {
			return ErrInvalidFormat
		}
		key.Physical = legacy
		return nil
	}
	if r, ok := legacyUnicodeRune(part); ok {
		key.Unicode = r
		return nil
	}
	if legacy, ok := legacyKeyName(part); ok {
		key.Physical = legacy
		return nil
	}
	if strings.HasPrefix(part, "key_") {
		if len(part) != len("key_a") {
			return ErrInvalidFormat
		}
		key.Physical = part
		return nil
	}
	r := []rune(part)
	if len(r) != 1 {
		return ErrInvalidFormat
	}
	key.Unicode = r[0]
	return nil
}
func (m Mods) String() string {
	var b strings.Builder
	add := func(s string) {
		if b.Len() > 0 {
			b.WriteByte('+')
		}
		b.WriteString(s)
	}
	if m&ModShift != 0 {
		add("shift")
	}
	if m&ModCtrl != 0 {
		add("ctrl")
	}
	if m&ModAlt != 0 {
		add("alt")
	}
	if m&ModSuper != 0 {
		add("super")
	}
	return b.String()
}

func parseAction(b *Binding, s string) error {
	name, args := splitAction(s)
	args, err := validateActionArgs(name, args)
	if err != nil {
		return err
	}
	if name == "text" {
		b.Action = Action{Name: "text", Text: strings.Join(args, ":")}
		return nil
	}
	b.Action = Action{Name: name, Args: args}
	return nil
}

func splitAction(s string) (string, []string) {
	if i := strings.IndexByte(s, ':'); i >= 0 {
		return s[:i], strings.Split(s[i+1:], ",")
	}
	return s, nil
}

func validateActionArgs(name string, args []string) ([]string, error) {
	switch name {
	case "ignore", "reset_font_size", "new_tab", "new_window", "close_surface", "quit", "toggle_fullscreen", "unbind":
		if len(args) != 0 {
			return nil, ErrInvalidFormat
		}
		return args, nil
	case "text":
		return args, nil
	case "csi", "esc", "set_surface_title", "set_tab_title":
		if len(args) != 1 || args[0] == "" {
			return nil, ErrInvalidFormat
		}
		return args, nil
	case "new_split":
		return validateNewSplitArgs(args)
	case "increase_font_size", "decrease_font_size", "set_font_size", "scroll_page_fractional":
		return requireFloatArg(args)
	case "copy_to_clipboard":
		return validateClipboardArgs(args)
	case "write_screen_file":
		return validateWriteScreenArgs(args)
	case "jump_to_prompt":
		return requireIntArg(args)
	case "resize_split":
		return validateResizeSplitArgs(args)
	default:
		return nil, ErrInvalidAction
	}
}

func validateNewSplitArgs(args []string) ([]string, error) {
	if len(args) > 1 {
		return nil, ErrInvalidFormat
	}
	if len(args) == 0 {
		return []string{"auto"}, nil
	}
	switch args[0] {
	case "right", "left", "up", "down", "auto":
		return args, nil
	default:
		return nil, ErrInvalidFormat
	}
}

func requireFloatArg(args []string) ([]string, error) {
	if len(args) != 1 {
		return nil, ErrInvalidFormat
	}
	if _, err := strconv.ParseFloat(args[0], 32); err != nil {
		return nil, ErrInvalidFormat
	}
	return args, nil
}

func requireIntArg(args []string) ([]string, error) {
	if len(args) != 1 {
		return nil, ErrInvalidFormat
	}
	if _, err := strconv.Atoi(args[0]); err != nil {
		return nil, ErrInvalidFormat
	}
	return args, nil
}

func validateClipboardArgs(args []string) ([]string, error) {
	if len(args) > 1 {
		return nil, ErrInvalidFormat
	}
	if len(args) == 0 {
		args = []string{"mixed"}
	}
	switch args[0] {
	case "mixed", "html", "plain", "text":
		return args, nil
	default:
		return nil, ErrInvalidFormat
	}
}

func validateWriteScreenArgs(args []string) ([]string, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, ErrInvalidFormat
	}
	if args[0] != "copy" && args[0] != "paste" {
		return nil, ErrInvalidFormat
	}
	if len(args) == 2 && args[1] != "html" && args[1] != "plain" {
		return nil, ErrInvalidFormat
	}
	return args, nil
}

func validateResizeSplitArgs(args []string) ([]string, error) {
	if len(args) != 2 {
		return nil, ErrInvalidFormat
	}
	switch args[0] {
	case "up", "down", "left", "right":
	default:
		return nil, ErrInvalidFormat
	}
	if _, err := strconv.Atoi(args[1]); err != nil {
		return nil, ErrInvalidFormat
	}
	return args, nil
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
