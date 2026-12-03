package color

import (
	"fmt"
	"strconv"
	"strings"
)

// basic HTML/CSS named colors plus ANSI aliases.
var namedColors = map[string]Color{
	"black":   RGBColor(0x00, 0x00, 0x00),
	"silver":  RGBColor(0xc0, 0xc0, 0xc0),
	"gray":    RGBColor(0x80, 0x80, 0x80),
	"grey":    RGBColor(0x80, 0x80, 0x80),
	"white":   RGBColor(0xff, 0xff, 0xff),
	"maroon":  RGBColor(0x80, 0x00, 0x00),
	"red":     RGBColor(0xff, 0x00, 0x00),
	"purple":  RGBColor(0x80, 0x00, 0x80),
	"fuchsia": RGBColor(0xff, 0x00, 0xff),
	"magenta": RGBColor(0xff, 0x00, 0xff),
	"green":   RGBColor(0x00, 0x80, 0x00),
	"lime":    RGBColor(0x00, 0xff, 0x00),
	"olive":   RGBColor(0x80, 0x80, 0x00),
	"yellow":  RGBColor(0xff, 0xff, 0x00),
	"navy":    RGBColor(0x00, 0x00, 0x80),
	"blue":    RGBColor(0x00, 0x00, 0xff),
	"teal":    RGBColor(0x00, 0x80, 0x80),
	"aqua":    RGBColor(0x00, 0xff, 0xff),
	"cyan":    RGBColor(0x00, 0xff, 0xff),
}

// Parse parses an X11-style color specification: "#rgb", "#rrggbb",
// "rgb:r/g/b" with 1-4 hex digits per component, or a basic CSS color name.
func Parse(spec string) (Color, bool) {
	s := strings.TrimSpace(spec)
	if s == "" {
		return Default, false
	}
	if c, ok := namedColors[strings.ToLower(s)]; ok {
		return c, true
	}
	if strings.HasPrefix(s, "#") {
		h := s[1:]
		switch len(h) {
		case 3:
			r, err1 := strconv.ParseUint(h[0:1], 16, 8)
			g, err2 := strconv.ParseUint(h[1:2], 16, 8)
			b, err3 := strconv.ParseUint(h[2:3], 16, 8)
			if err1 != nil || err2 != nil || err3 != nil {
				return Default, false
			}
			return RGBColor(uint8(r)*17, uint8(g)*17, uint8(b)*17), true
		case 6:
			v, err := strconv.ParseUint(h, 16, 32)
			if err != nil {
				return Default, false
			}
			return RGBColor(uint8(v>>16), uint8(v>>8), uint8(v)), true
		}
		return Default, false
	}
	if !strings.HasPrefix(s, "rgb:") {
		return Default, false
	}
	parts := strings.Split(s[4:], "/")
	if len(parts) != 3 {
		return Default, false
	}
	var comps [3]uint8
	for i, part := range parts {
		if len(part) < 1 || len(part) > 4 {
			return Default, false
		}
		v, err := strconv.ParseUint(part, 16, 16)
		if err != nil {
			return Default, false
		}
		switch len(part) {
		case 1:
			comps[i] = uint8(v * 17)
		case 2:
			comps[i] = uint8(v)
		case 3:
			comps[i] = uint8(v >> 4)
		case 4:
			comps[i] = uint8(v >> 8)
		}
	}
	return RGBColor(comps[0], comps[1], comps[2]), true
}

// Format renders a color the way xterm answers color queries: "rgb:rrrr/gggg/bbbb".
func Format(c Color) string {
	if c.IsDefault() || c.IsPalette() {
		return "rgb:0000/0000/0000"
	}
	r, g, b := c.RGB()
	return fmt.Sprintf("rgb:%04x/%04x/%04x", uint16(r)*257, uint16(g)*257, uint16(b)*257)
}
