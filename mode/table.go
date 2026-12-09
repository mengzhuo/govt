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

var entries = []entry{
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

func modeFromTag(value uint16, ansi bool) (Mode, bool) {
	switch {
	case value == 2 && ansi == true:
		return modeFor(2, true), true
	case value == 4 && ansi == true:
		return modeFor(4, true), true
	case value == 12 && ansi == true:
		return modeFor(12, true), true
	case value == 20 && ansi == true:
		return modeFor(20, true), true
	case value == 1 && ansi == false:
		return modeFor(1, false), true
	case value == 3 && ansi == false:
		return modeFor(3, false), true
	case value == 4 && ansi == false:
		return modeFor(4, false), true
	case value == 5 && ansi == false:
		return modeFor(5, false), true
	case value == 6 && ansi == false:
		return modeFor(6, false), true
	case value == 7 && ansi == false:
		return modeFor(7, false), true
	case value == 8 && ansi == false:
		return modeFor(8, false), true
	case value == 9 && ansi == false:
		return modeFor(9, false), true
	case value == 12 && ansi == false:
		return modeFor(12, false), true
	case value == 25 && ansi == false:
		return modeFor(25, false), true
	case value == 40 && ansi == false:
		return modeFor(40, false), true
	case value == 45 && ansi == false:
		return modeFor(45, false), true
	case value == 47 && ansi == false:
		return modeFor(47, false), true
	case value == 66 && ansi == false:
		return modeFor(66, false), true
	case value == 67 && ansi == false:
		return modeFor(67, false), true
	case value == 69 && ansi == false:
		return modeFor(69, false), true
	case value == 1000 && ansi == false:
		return modeFor(1000, false), true
	case value == 1002 && ansi == false:
		return modeFor(1002, false), true
	case value == 1003 && ansi == false:
		return modeFor(1003, false), true
	case value == 1004 && ansi == false:
		return modeFor(1004, false), true
	case value == 1005 && ansi == false:
		return modeFor(1005, false), true
	case value == 1006 && ansi == false:
		return modeFor(1006, false), true
	case value == 1007 && ansi == false:
		return modeFor(1007, false), true
	case value == 1015 && ansi == false:
		return modeFor(1015, false), true
	case value == 1016 && ansi == false:
		return modeFor(1016, false), true
	case value == 1035 && ansi == false:
		return modeFor(1035, false), true
	case value == 1036 && ansi == false:
		return modeFor(1036, false), true
	case value == 1039 && ansi == false:
		return modeFor(1039, false), true
	case value == 1045 && ansi == false:
		return modeFor(1045, false), true
	case value == 1047 && ansi == false:
		return modeFor(1047, false), true
	case value == 1048 && ansi == false:
		return modeFor(1048, false), true
	case value == 1049 && ansi == false:
		return modeFor(1049, false), true
	case value == 2004 && ansi == false:
		return modeFor(2004, false), true
	case value == 2026 && ansi == false:
		return modeFor(2026, false), true
	case value == 2027 && ansi == false:
		return modeFor(2027, false), true
	case value == 2031 && ansi == false:
		return modeFor(2031, false), true
	case value == 2033 && ansi == false:
		return modeFor(2033, false), true
	case value == 2048 && ansi == false:
		return modeFor(2048, false), true
	case value == 5522 && ansi == false:
		return modeFor(5522, false), true
	}
	return 0, false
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
	for _, e := range entries {
		if modeFor(e.value, e.ansi) == m {
			return e.configurable
		}
	}
	return false
}

// Values stores current, reset-default, and saved mode values.
type Values struct {
	current  map[Mode]bool
	defaults map[Mode]bool
	saved    map[Mode]bool
}

func (v *Values) init() {
	if v.current != nil {
		return
	}
	v.current = make(map[Mode]bool, len(entries))
	v.defaults = make(map[Mode]bool, len(entries))
	v.saved = make(map[Mode]bool, len(entries))
	for _, e := range entries {
		m := modeFor(e.value, e.ansi)
		v.current[m] = e.def
		v.defaults[m] = e.def
	}
}

// Reset restores current values to their defaults and clears saved values.
func (v *Values) Reset() {
	v.init()
	for m := range v.current {
		v.current[m] = v.defaults[m]
	}
	for m := range v.saved {
		delete(v.saved, m)
	}
}

// Set changes the current value of mode.
func (v *Values) Set(m Mode, on bool) { v.init(); v.current[m] = on }

// SetDefault changes both the current and reset-default value of mode.
func (v *Values) SetDefault(m Mode, on bool) {
	v.init()
	v.current[m] = on
	v.defaults[m] = on
}

// Get returns the current value of mode.
func (v *Values) Get(m Mode) bool { v.init(); return v.current[m] }

// Default returns the reset-default value of mode.
func (v *Values) Default(m Mode) bool { v.init(); return v.defaults[m] }

// Save records the current value of mode for a later Restore.
func (v *Values) Save(m Mode) { v.init(); v.saved[m] = v.current[m] }

// Restore restores the saved value and returns it. Unset saved values restore
// to false, matching the single-save XTSAVE/XTRESTORE model.
func (v *Values) Restore(m Mode) bool {
	v.init()
	v.current[m] = v.saved[m]
	return v.current[m]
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
