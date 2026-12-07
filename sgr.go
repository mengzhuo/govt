package govt

import (
	"fmt"
	"strconv"
	"strings"
)

// sgr applies an SGR (CSI m) sequence to the current pen.
func (t *Terminal) sgr(p *CSIParams) {
	st := &t.screen.pen
	if fail := t.screen.styleAllocFail; fail != nil {
		before := *st
		defer func() {
			if fail() {
				t.screen.pen = before
			}
		}()
	}
	if p.N == 0 {
		*st = Style{}
		return
	}
	for i := 0; i < p.N; i++ {
		v := int(p.V[i])
		colon := p.ColonAfter(i)
		if colon && v != 4 && v != 38 && v != 48 && v != 58 {
			i = colonEnd(p, i)
			continue
		}
		switch {
		case v == 0:
			*st = Style{}
		case v == 1:
			st.Attrs |= AttrBold
		case v == 2:
			st.Attrs |= AttrFaint
		case v == 3:
			st.Attrs |= AttrItalic
		case v == 4:
			if colon {
				if i+1 >= p.N || p.ColonAfter(i+1) {
					i = colonEnd(p, i)
					continue
				}
				u := UnderlineStyle(p.V[i+1])
				if u > UnderlineDashed {
					u = UnderlineSingle
				}
				st.SetUnderline(u)
				i++
			} else {
				st.SetUnderline(UnderlineSingle)
			}
		case v == 5:
			st.Attrs |= AttrBlink
		case v == 6:
			st.Attrs |= AttrBlink
		case v == 7:
			st.Attrs |= AttrReverse
		case v == 8:
			st.Attrs |= AttrConceal
		case v == 9:
			st.Attrs |= AttrStrike
		case v >= 10 && v <= 19:
			// font selection: ignored
		case v == 21:
			st.SetUnderline(UnderlineDouble)
		case v == 22:
			st.Attrs &^= AttrBold | AttrFaint
		case v == 23:
			st.Attrs &^= AttrItalic
		case v == 24:
			st.ResetUnderline()
		case v == 25:
			st.Attrs &^= AttrBlink | AttrRapidBlink
		case v == 27:
			st.Attrs &^= AttrReverse
		case v == 28:
			st.Attrs &^= AttrConceal
		case v == 29:
			st.Attrs &^= AttrStrike
		case v >= 30 && v <= 37:
			st.FG = PaletteColor(uint8(v - 30))
		case v == 38, v == 48, v == 58:
			c, next, ok := parseExtendedColor(p, i)
			if !ok {
				i = next - 1
				continue
			}
			switch v {
			case 38:
				st.FG = c
			case 48:
				st.BG = c
			case 58:
				st.UnderlineColor = c
			}
			i = next - 1
		case v == 39:
			st.FG = ColorDefault
		case v >= 40 && v <= 47:
			st.BG = PaletteColor(uint8(v - 40))
		case v == 49:
			st.BG = ColorDefault
		case v == 53:
			st.Attrs |= AttrOverline
		case v == 55:
			st.Attrs &^= AttrOverline
		case v == 59:
			st.UnderlineColor = ColorDefault
		case v >= 90 && v <= 97:
			st.FG = PaletteColor(uint8(v - 90 + 8))
		case v >= 100 && v <= 107:
			st.BG = PaletteColor(uint8(v - 100 + 8))
		}
	}
}

// colonEnd returns the last parameter connected to i by colon separators.
func colonEnd(p *CSIParams, i int) int {
	j := i
	for j < p.N-1 && p.ColonAfter(j) {
		j++
	}
	return j
}

// parseExtendedColor parses the arguments of SGR 38/48/58 starting at index i.
// It returns the color and the index of the first parameter after the color.
func parseExtendedColor(p *CSIParams, i int) (Color, int, bool) {
	if i+1 >= p.N {
		return 0, p.N, false
	}
	colon := p.ColonAfter(i)
	kind := int(p.V[i+1])
	if colon {
		switch kind {
		case 5:
			if i+2 >= p.N {
				return 0, colonEnd(p, i) + 1, false
			}
			idx := p.V[i+2]
			if idx > 255 {
				return 0, colonEnd(p, i) + 1, false
			}
			return PaletteColor(uint8(idx)), i + 3, true
		case 2:
			count := 0
			for j := i + 1; j < p.N-1 && p.ColonAfter(j); j++ {
				count++
			}
			switch count {
			case 3:
				if i+4 >= p.N {
					return 0, colonEnd(p, i) + 1, false
				}
				return RGBColor(clampChannel(p.V[i+2]), clampChannel(p.V[i+3]), clampChannel(p.V[i+4])), i + 5, true
			case 4:
				if i+5 >= p.N {
					return 0, colonEnd(p, i) + 1, false
				}
				return RGBColor(clampChannel(p.V[i+3]), clampChannel(p.V[i+4]), clampChannel(p.V[i+5])), i + 6, true
			default:
				return 0, colonEnd(p, i) + 1, false
			}
		}
		return 0, colonEnd(p, i) + 1, false
	}
	switch kind {
	case 5:
		if i+2 >= p.N {
			return 0, p.N, false
		}
		idx := p.V[i+2]
		if idx > 255 {
			return 0, p.N, false
		}
		return PaletteColor(uint8(idx)), i + 3, true
	case 2:
		if i+4 >= p.N {
			return 0, p.N, false
		}
		return RGBColor(clampChannel(p.V[i+2]), clampChannel(p.V[i+3]), clampChannel(p.V[i+4])), i + 5, true
	}
	return 0, i + 1, false
}

func clampChannel(v uint16) uint8 {
	if v > 255 {
		return 255
	}
	return uint8(v)
}

// sgrString renders a style as an SGR sequence body ending in 'm'. It is used
// to answer DECRQSS "m" queries.
func sgrString(st Style) string {
	parts := []string{"0"}
	if st.Attrs&AttrBold != 0 {
		parts = append(parts, "1")
	}
	if st.Attrs&AttrFaint != 0 {
		parts = append(parts, "2")
	}
	if st.Attrs&AttrItalic != 0 {
		parts = append(parts, "3")
	}
	switch st.Underline() {
	case UnderlineSingle:
		parts = append(parts, "4")
	case UnderlineDouble:
		parts = append(parts, "4:2")
	case UnderlineCurly:
		parts = append(parts, "4:3")
	case UnderlineDotted:
		parts = append(parts, "4:4")
	case UnderlineDashed:
		parts = append(parts, "4:5")
	}
	if st.Attrs&AttrOverline != 0 {
		parts = append(parts, "53")
	}
	if st.Attrs&AttrBlink != 0 {
		parts = append(parts, "5")
	}
	if st.Attrs&AttrReverse != 0 {
		parts = append(parts, "7")
	}
	if st.Attrs&AttrConceal != 0 {
		parts = append(parts, "8")
	}
	if st.Attrs&AttrStrike != 0 {
		parts = append(parts, "9")
	}
	parts = append(parts, colorSGR(st.FG, 30, 90, 38)...)
	parts = append(parts, colorSGR(st.BG, 40, 100, 48)...)
	if !st.UnderlineColor.IsDefault() {
		parts = append(parts, colorSGR(st.UnderlineColor, 0, 0, 58)...)
	}
	return strings.Join(parts, ";") + "m"
}

func colorSGR(c Color, base, bright, ext int) []string {
	if c.IsDefault() {
		return nil
	}
	if c.IsPalette() {
		idx := c.PaletteIndex()
		if idx < 8 && base != 0 {
			return []string{strconv.Itoa(base + int(idx))}
		}
		if idx >= 8 && idx < 16 && bright != 0 {
			return []string{strconv.Itoa(bright + int(idx) - 8)}
		}
		return []string{fmt.Sprintf("%d:5:%d", ext, idx)}
	}
	r, g, b := c.RGB()
	return []string{fmt.Sprintf("%d:2::%d:%d:%d", ext, r, g, b)}
}
