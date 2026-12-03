package govt

import (
	"fmt"
	"strconv"
	"strings"
)

// sgr applies an SGR (CSI m) sequence to the current pen.
func (t *Terminal) sgr(p *CSIParams) {
	st := &t.screen.pen
	if p.N == 0 {
		*st = Style{}
		return
	}
	for i := 0; i < p.N; i++ {
		v := int(p.V[i])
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
			if p.ColonAfter(i) && i+1 < p.N {
				u := UnderlineStyle(p.V[i+1])
				if u > UnderlineDashed {
					u = UnderlineNone
				}
				st.SetUnderline(u)
				i++
			} else {
				st.SetUnderline(UnderlineSingle)
			}
		case v == 5:
			st.Attrs |= AttrBlink
		case v == 6:
			st.Attrs |= AttrRapidBlink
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

// parseExtendedColor parses the arguments of SGR 38/48/58 starting at index i.
// It returns the color and the index of the first parameter after the color.
func parseExtendedColor(p *CSIParams, i int) (Color, int, bool) {
	if i+1 >= p.N {
		return 0, i + 2, false
	}
	colon := p.ColonAfter(i)
	kind := int(p.V[i+1])
	switch kind {
	case 5:
		if i+2 >= p.N {
			return 0, i + 3, false
		}
		idx := p.V[i+2]
		if idx > 255 {
			return 0, i + 3, false
		}
		return PaletteColor(uint8(idx)), i + 3, true
	case 2:
		if !colon {
			if i+4 >= p.N {
				return 0, i + 5, false
			}
			return RGBColor(clampChannel(p.V[i+2]), clampChannel(p.V[i+3]), clampChannel(p.V[i+4])), i + 5, true
		}
		vals := make([]int, 0, 5)
		j := i + 1
		for {
			vals = append(vals, int(p.V[j]))
			if j+1 >= p.N || !p.ColonAfter(j) {
				break
			}
			j++
			if j >= p.N {
				break
			}
		}
		rest := vals[1:]
		if len(rest) >= 4 {
			rest = rest[1:]
		}
		if len(rest) < 3 {
			return 0, j + 1, false
		}
		return RGBColor(clampChannel(uint16(rest[0])), clampChannel(uint16(rest[1])), clampChannel(uint16(rest[2]))), j + 1, true
	}
	return 0, i + 2, false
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
		parts = append(parts, "21")
	case UnderlineCurly:
		parts = append(parts, "4:3")
	case UnderlineDotted:
		parts = append(parts, "4:4")
	case UnderlineDashed:
		parts = append(parts, "4:5")
	}
	if st.Attrs&AttrBlink != 0 {
		parts = append(parts, "5")
	}
	if st.Attrs&AttrRapidBlink != 0 {
		parts = append(parts, "6")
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
	if st.Attrs&AttrOverline != 0 {
		parts = append(parts, "53")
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
		return []string{fmt.Sprintf("%d;5;%d", ext, idx)}
	}
	r, g, b := c.RGB()
	return []string{fmt.Sprintf("%d;2;%d;%d;%d", ext, r, g, b)}
}
