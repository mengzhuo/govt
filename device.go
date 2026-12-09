package govt

import (
	"fmt"
	"strconv"
	"strings"
)

// ColorScheme is the color scheme reported for CSI ? 996 n.
type ColorScheme uint8

const (
	ColorSchemeLight ColorScheme = iota
	ColorSchemeDark
)

// Visibility is the visibility reported for CSI ? 998 n.
type Visibility uint8

const (
	VisibilityPotentiallyVisible Visibility = iota
	VisibilityNotVisible
)

func encodeColorSchemeReport(s ColorScheme) string {
	if s == ColorSchemeLight {
		return "\x1b[?997;2n"
	}
	return "\x1b[?997;1n"
}

func encodeVisibilityReport(v Visibility) string {
	if v == VisibilityNotVisible {
		return "\x1b[?999;2n"
	}
	return "\x1b[?999;1n"
}

// Report encodes the color-scheme report for CSI ? 996 n.
func (s ColorScheme) Report() string { return encodeColorSchemeReport(s) }

// Report encodes the visibility report for CSI ? 998 n.
func (v Visibility) Report() string { return encodeVisibilityReport(v) }

// DAPrimary encodes a primary device attributes response.
type DAPrimary struct {
	Features    []int
	Conformance int
}

func (p DAPrimary) Encode() string {
	level := p.Conformance
	if level == 0 {
		level = 62
	}
	features := p.Features
	if features == nil {
		features = []int{22}
	}
	if len(features) == 0 {
		return fmt.Sprintf("\x1b[?%dc", level)
	}
	var b strings.Builder
	b.WriteString("\x1b[?")
	b.WriteString(strconv.Itoa(level))
	for _, f := range features {
		b.WriteByte(';')
		b.WriteString(strconv.Itoa(f))
	}
	b.WriteByte('c')
	return b.String()
}

// DASecondary encodes a secondary device attributes response.
type DASecondary struct {
	Version int
}

func (d DASecondary) Encode() string {
	v := d.Version
	if v == 0 {
		v = 1
	}
	return fmt.Sprintf("\x1b[>%d;0;0c", v)
}

// DATertiary encodes a tertiary device attributes response.
type DATertiary struct {
	UnitID uint32
}

func (d DATertiary) Encode() string {
	return fmt.Sprintf("\x1bP!|%08X\x1b\\", d.UnitID)
}
