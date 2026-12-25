package mode

import "fmt"

// Mode identifies one settable terminal mode. Bit 15 marks ANSI modes so the
// same numeric value can identify different ANSI and DEC modes.
type Mode uint16

const (
	modeANSI Mode = 1 << 15
	modeMask Mode = modeANSI - 1
)

// Value returns the numeric mode value.
func (m Mode) Value() uint16 { return uint16(m) & uint16(modeMask) }

// ANSI reports whether this is an ANSI mode rather than a DEC private mode.
func (m Mode) ANSI() bool { return m&modeANSI != 0 }

// Tag is a DECRPM mode tag. The value may be larger than a supported Mode.
type Tag struct {
	Value uint16
	ANSI  bool
}

// Tag returns the DECRPM tag for m.
func (m Mode) Tag() Tag { return Tag{Value: m.Value(), ANSI: m.ANSI()} }

// ReportState is the state byte in a DECRPM response.
type ReportState uint8

const (
	ReportNotRecognized ReportState = iota
	ReportSet
	ReportReset
	ReportPermanentlySet
	ReportPermanentlyReset
)

// Report is a DECRPM response.
type Report struct {
	Tag   Tag
	State ReportState
}

// MaxReportSize is the maximum encoded DECRPM response size.
const MaxReportSize = len("\x1b[?65535;4$y")

// Encode returns the DECRPM response sequence.
func (r Report) Encode() string {
	prefix := "?"
	if r.Tag.ANSI {
		prefix = ""
	}
	return fmt.Sprintf("\x1b[%s%d;%d$y", prefix, r.Tag.Value, r.State)
}

type entry struct {
	name         string
	value        uint16
	ansi         bool
	def          bool
	configurable bool
}

var entries = [...]entry{
	{"disable_keyboard", 2, true, false, true},
	{"insert", 4, true, false, true},
	{"send_receive_mode", 12, true, true, true},
	{"linefeed", 20, true, false, true},
	{"cursor_keys", 1, false, false, true},
	{"132_column", 3, false, false, false},
	{"slow_scroll", 4, false, false, true},
	{"reverse_colors", 5, false, false, true},
	{"origin", 6, false, false, false},
	{"wraparound", 7, false, true, true},
	{"autorepeat", 8, false, false, true},
	{"mouse_event_x10", 9, false, false, false},
	{"cursor_blinking", 12, false, true, false},
	{"cursor_visible", 25, false, true, true},
	{"enable_mode_3", 40, false, false, true},
	{"reverse_wrap", 45, false, false, true},
	{"alt_screen_legacy", 47, false, false, false},
	{"keypad_keys", 66, false, false, true},
	{"backarrow_key_mode", 67, false, false, true},
	{"enable_left_and_right_margin", 69, false, false, false},
	{"mouse_event_normal", 1000, false, false, false},
	{"mouse_event_button", 1002, false, false, false},
	{"mouse_event_any", 1003, false, false, false},
	{"focus_event", 1004, false, false, true},
	{"mouse_format_utf8", 1005, false, false, false},
	{"mouse_format_sgr", 1006, false, false, false},
	{"mouse_alternate_scroll", 1007, false, true, false},
	{"mouse_format_urxvt", 1015, false, false, false},
	{"mouse_format_sgr_pixels", 1016, false, false, false},
	{"ignore_keypad_with_numlock", 1035, false, true, true},
	{"alt_esc_prefix", 1036, false, true, true},
	{"alt_sends_escape", 1039, false, false, true},
	{"reverse_wrap_extended", 1045, false, false, true},
	{"alt_screen", 1047, false, false, false},
	{"save_cursor", 1048, false, false, false},
	{"alt_screen_save_cursor_clear_enter", 1049, false, false, false},
	{"bracketed_paste", 2004, false, false, true},
	{"synchronized_output", 2026, false, false, false},
	{"grapheme_cluster", 2027, false, false, true},
	{"report_color_scheme", 2031, false, false, true},
	{"report_visibility", 2033, false, false, false},
	{"in_band_size_reports", 2048, false, false, true},
	{"kitty_paste_events", 5522, false, false, true},
}

func modeFor(value uint16, ansi bool) Mode {
	m := Mode(value)
	if ansi {
		m |= modeANSI
	}
	return m
}

// modeIndexByMode maps a Mode directly to its compact entries index (plus
// one, with zero meaning unrecognized). Mode is a uint16, so this avoids a map
// lookup in the hot Get/Set paths.
var modeIndexByMode = func() [1 << 16]uint8 {
	var table [1 << 16]uint8
	for i, e := range entries {
		m := modeFor(e.value, e.ansi)
		if table[m] == 0 {
			table[m] = uint8(i + 1)
		}
	}
	return table
}()

func modeIndexOf(m Mode) (int, bool) {
	idx := modeIndexByMode[m]
	if idx == 0 {
		return 0, false
	}
	return int(idx - 1), true
}

func modeFromTag(value uint16, ansi bool) (Mode, bool) {
	m := modeFor(value, ansi)
	if modeIndexByMode[m] == 0 {
		return 0, false
	}
	return m, true
}

// ModeFromInt returns the supported mode for a numeric value and namespace.
func ModeFromInt(value uint16, ansi bool) (Mode, bool) {
	if value > uint16(modeMask) {
		return 0, false
	}
	return modeFromTag(value, ansi)
}

// DefaultConfigurable reports whether an embedder may safely use mode as a
// reset default.
func DefaultConfigurable(m Mode) bool {
	idx, ok := modeIndexOf(m)
	return ok && entries[idx].configurable
}

// Values stores current, reset-default, and saved mode values. Supported modes
// are stored in compact bitsets indexed by their entry; unrecognized modes use
// lazily created overflow maps so the old permissive API behavior is kept.
type Values struct {
	current  modeBitset
	defaults modeBitset
	saved    modeBitset
	overflow *modeOverflow
	inited   bool
}

const modeBitsetWords = (len(entries) + 63) / 64

type modeBitset [modeBitsetWords]uint64

func (b *modeBitset) set(i int, on bool) {
	word, bit := i/64, uint64(1)<<uint(i%64)
	if on {
		b[word] |= bit
	} else {
		b[word] &^= bit
	}
}

func (b *modeBitset) get(i int) bool {
	return b[i/64]&(uint64(1)<<uint(i%64)) != 0
}

type modeOverflow struct {
	current  map[Mode]bool
	defaults map[Mode]bool
	saved    map[Mode]bool
}

func (v *Values) overflowMaps() *modeOverflow {
	if v.overflow == nil {
		v.overflow = &modeOverflow{
			current:  make(map[Mode]bool),
			defaults: make(map[Mode]bool),
			saved:    make(map[Mode]bool),
		}
	}
	return v.overflow
}

func (v *Values) init() {
	if v.inited {
		return
	}
	v.inited = true
	for i, e := range entries {
		if e.def {
			v.defaults.set(i, true)
		}
	}
	v.current = v.defaults
}

// Reset restores current values to their defaults and clears saved values.
func (v *Values) Reset() {
	v.init()
	v.current = v.defaults
	v.saved = modeBitset{}
	if v.overflow != nil {
		for m := range v.overflow.current {
			v.overflow.current[m] = v.overflow.defaults[m]
		}
		clear(v.overflow.saved)
	}
}

// Set changes the current value of mode.
func (v *Values) Set(m Mode, on bool) {
	v.init()
	if i, ok := modeIndexOf(m); ok {
		v.current.set(i, on)
		return
	}
	v.overflowMaps().current[m] = on
}

// SetDefault changes both the current and reset-default value of mode.
func (v *Values) SetDefault(m Mode, on bool) {
	v.init()
	if i, ok := modeIndexOf(m); ok {
		v.current.set(i, on)
		v.defaults.set(i, on)
		return
	}
	o := v.overflowMaps()
	o.current[m] = on
	o.defaults[m] = on
}

// Get returns the current value of mode.
func (v *Values) Get(m Mode) bool {
	v.init()
	if i, ok := modeIndexOf(m); ok {
		return v.current.get(i)
	}
	if v.overflow != nil {
		return v.overflow.current[m]
	}
	return false
}

// Default returns the reset-default value of mode.
func (v *Values) Default(m Mode) bool {
	v.init()
	if i, ok := modeIndexOf(m); ok {
		return v.defaults.get(i)
	}
	if v.overflow != nil {
		return v.overflow.defaults[m]
	}
	return false
}

// Save records the current value of mode for a later Restore.
func (v *Values) Save(m Mode) {
	v.init()
	if i, ok := modeIndexOf(m); ok {
		v.saved.set(i, v.current.get(i))
		return
	}
	o := v.overflowMaps()
	o.saved[m] = o.current[m]
}

// Restore restores the saved value and returns it. Unset saved values restore
// to false, matching the single-save XTSAVE/XTRESTORE model.
func (v *Values) Restore(m Mode) bool {
	v.init()
	if i, ok := modeIndexOf(m); ok {
		on := v.saved.get(i)
		v.current.set(i, on)
		return on
	}
	o := v.overflowMaps()
	on := o.saved[m]
	o.current[m] = on
	return on
}

// GetReport returns the DECRPM report for tag.
func (v *Values) GetReport(tag Tag) Report {
	if !tag.ANSI && tag.Value == 117 {
		return Report{Tag: tag, State: ReportPermanentlyReset}
	}
	if tag.ANSI {
		switch tag.Value {
		case 1, 5, 7, 10, 11, 13, 14, 15, 16, 17, 18, 19:
			return Report{Tag: tag, State: ReportPermanentlyReset}
		}
	}
	m, ok := ModeFromInt(tag.Value, tag.ANSI)
	if !ok {
		return Report{Tag: tag, State: ReportNotRecognized}
	}
	if v.Get(m) {
		return Report{Tag: tag, State: ReportSet}
	}
	return Report{Tag: tag, State: ReportReset}
}
