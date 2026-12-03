package input

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Remap errors.
var (
	ErrMissingAssignment = errors.New("missing assignment")
	ErrInvalidMod        = errors.New("invalid modifier")
	ErrInvalidValue      = errors.New("invalid value")
)

// Side identifies the left or right instance of a modifier.
type Side uint8

const (
	SideLeft Side = iota
	SideRight
)

// RemapSides stores the side of each modifier.
type RemapSides struct {
	Shift, Ctrl, Alt, Super Side
}

// RemapMods is one modifier plus its side for key remapping.
type RemapMods struct {
	Shift, Ctrl, Alt, Super bool
	Sides                   RemapSides
}

type remapEntry struct {
	from RemapMods
	to   RemapMods
}

// RemapSet maps modifier keys to other modifier keys.
type RemapSet struct {
	entries []remapEntry
}

func remapKey(m RemapMods) string {
	var b strings.Builder
	if m.Shift {
		fmt.Fprintf(&b, "s%d", m.Sides.Shift)
	}
	if m.Ctrl {
		fmt.Fprintf(&b, "c%d", m.Sides.Ctrl)
	}
	if m.Alt {
		fmt.Fprintf(&b, "a%d", m.Sides.Alt)
	}
	if m.Super {
		fmt.Fprintf(&b, "m%d", m.Sides.Super)
	}
	return b.String()
}

func parseRemapMod(s string) (RemapMods, bool, error) {
	side := SideLeft
	sided := false
	if i := strings.IndexByte(s, '_'); i >= 0 {
		switch s[:i] {
		case "left":
			side = SideLeft
		case "right":
			side = SideRight
		default:
			return RemapMods{}, false, ErrInvalidMod
		}
		s = s[i+1:]
		sided = true
	}
	var m RemapMods
	switch s {
	case "shift":
		m.Shift = true
	case "ctrl", "control":
		m.Ctrl = true
	case "alt", "opt", "option":
		m.Alt = true
	case "super", "cmd", "command":
		m.Super = true
	default:
		return RemapMods{}, false, ErrInvalidMod
	}
	if sided {
		switch {
		case m.Shift:
			m.Sides.Shift = side
		case m.Ctrl:
			m.Sides.Ctrl = side
		case m.Alt:
			m.Sides.Alt = side
		case m.Super:
			m.Sides.Super = side
		}
	}
	return m, sided, nil
}

func setRemapSide(m *RemapMods, side Side) {
	switch {
	case m.Shift:
		m.Sides.Shift = side
	case m.Ctrl:
		m.Sides.Ctrl = side
	case m.Alt:
		m.Sides.Alt = side
	case m.Super:
		m.Sides.Super = side
	}
}

// Parse adds one modifier mapping such as "ctrl=super" or
// "left_alt=right_ctrl".
func (s *RemapSet) Parse(value string) error {
	eq := strings.IndexByte(value, '=')
	if eq < 0 || eq == 0 || eq == len(value)-1 {
		return ErrMissingAssignment
	}
	from, fromSided, err := parseRemapMod(value[:eq])
	if err != nil {
		return err
	}
	to, toSided, err := parseRemapMod(value[eq+1:])
	if err != nil {
		return err
	}
	if !toSided {
		setRemapSide(&to, SideLeft)
	}
	if fromSided {
		s.entries = append(s.entries, remapEntry{from: from, to: to})
		return nil
	}
	left, right := from, from
	setRemapSide(&left, SideLeft)
	setRemapSide(&right, SideRight)
	s.entries = append(s.entries, remapEntry{from: left, to: to}, remapEntry{from: right, to: to})
	return nil
}

// ParseCLI replaces the set with comma-separated mappings.
func (s *RemapSet) ParseCLI(value string) error {
	s.entries = nil
	if value == "" {
		return nil
	}
	for _, part := range strings.Split(value, ",") {
		if err := s.Parse(strings.TrimSpace(part)); err != nil {
			return ErrInvalidValue
		}
	}
	return nil
}

// Finalize is retained for API symmetry with Ghostty.
func (s *RemapSet) Finalize() {}

// Count returns the number of concrete mappings.
func (s *RemapSet) Count() int { return len(s.entries) }

// Clear removes all mappings.
func (s *RemapSet) Clear() { s.entries = nil }

// Clone returns an independent copy.
func (s *RemapSet) Clone() *RemapSet {
	c := &RemapSet{entries: make([]remapEntry, len(s.entries))}
	copy(c.entries, s.entries)
	return c
}

// Equal reports whether two sets contain the same mappings.
func (s *RemapSet) Equal(other *RemapSet) bool {
	if s == nil || other == nil {
		return s == other
	}
	if len(s.entries) != len(other.entries) {
		return false
	}
	seen := make(map[string]string, len(s.entries))
	for _, e := range s.entries {
		seen[remapKey(e.from)] = remapKey(e.to)
	}
	for _, e := range other.entries {
		if seen[remapKey(e.from)] != remapKey(e.to) {
			return false
		}
	}
	return true
}

// IsRemapped reports whether any source modifier is mapped.
func (s *RemapSet) IsRemapped(mods RemapMods) bool {
	for _, e := range s.entries {
		if remapEntryMatches(e, mods) {
			return true
		}
	}
	return false
}

func remapEntryMatches(e remapEntry, mods RemapMods) bool {
	if e.from.Shift {
		if !mods.Shift || mods.Sides.Shift != e.from.Sides.Shift {
			return false
		}
	}
	if e.from.Ctrl {
		if !mods.Ctrl || mods.Sides.Ctrl != e.from.Sides.Ctrl {
			return false
		}
	}
	if e.from.Alt {
		if !mods.Alt || mods.Sides.Alt != e.from.Sides.Alt {
			return false
		}
	}
	if e.from.Super {
		if !mods.Super || mods.Sides.Super != e.from.Sides.Super {
			return false
		}
	}
	return true
}

// Apply remaps mods if a mapping matches.
func (s *RemapSet) Apply(mods RemapMods) RemapMods {
	for _, e := range s.entries {
		if !remapEntryMatches(e, mods) {
			continue
		}
		if e.from.Shift {
			mods.Shift = false
			mods.Sides.Shift = SideLeft
		}
		if e.from.Ctrl {
			mods.Ctrl = false
			mods.Sides.Ctrl = SideLeft
		}
		if e.from.Alt {
			mods.Alt = false
			mods.Sides.Alt = SideLeft
		}
		if e.from.Super {
			mods.Super = false
			mods.Sides.Super = SideLeft
		}
		if e.to.Shift {
			mods.Shift = true
			mods.Sides.Shift = e.to.Sides.Shift
		}
		if e.to.Ctrl {
			mods.Ctrl = true
			mods.Sides.Ctrl = e.to.Sides.Ctrl
		}
		if e.to.Alt {
			mods.Alt = true
			mods.Sides.Alt = e.to.Sides.Alt
		}
		if e.to.Super {
			mods.Super = true
			mods.Sides.Super = e.to.Sides.Super
		}
		return mods
	}
	return mods
}

func formatRemapMod(m RemapMods) string {
	prefix := func(side Side) string {
		if side == SideRight {
			return "right_"
		}
		return "left_"
	}
	switch {
	case m.Shift:
		return prefix(m.Sides.Shift) + "shift"
	case m.Ctrl:
		return prefix(m.Sides.Ctrl) + "ctrl"
	case m.Alt:
		return prefix(m.Sides.Alt) + "alt"
	case m.Super:
		return prefix(m.Sides.Super) + "super"
	}
	return ""
}

// Format returns the mappings in config formatter form.
func (s *RemapSet) Format() string {
	entries := s.FormatEntries()
	if len(entries) == 0 {
		return "key-remap = \n"
	}
	var b strings.Builder
	for _, entry := range entries {
		b.WriteString("key-remap = ")
		b.WriteString(entry)
		b.WriteByte('\n')
	}
	return b.String()
}

// FormatEntries returns the mappings as sorted "from=to" strings.
func (s *RemapSet) FormatEntries() []string {
	out := make([]string, 0, len(s.entries))
	for _, e := range s.entries {
		out = append(out, formatRemapMod(e.from)+"="+formatRemapMod(e.to))
	}
	sort.Strings(out)
	return out
}
