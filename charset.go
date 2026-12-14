package govt

// Charset is a character set that can be designated into G0-G3.
type Charset uint8

const (
	CharsetASCII Charset = iota
	CharsetDECSpecial
	CharsetUK
)

// DesignateCharset maps a final byte of an ESC ( ) * + sequence to a
// charset. Unknown designations are ignored.
func DesignateCharset(final byte) (Charset, bool) {
	switch final {
	case 'B', 'A': // ASCII, or UK; A is "United Kingdom" in ECMA-35
		if final == 'A' {
			return CharsetUK, true
		}
		return CharsetASCII, true
	case '0':
		return CharsetDECSpecial, true
	case 'U': // null mapping, treat as ASCII
		return CharsetASCII, true
	default:
		return CharsetASCII, false
	}
}

var decSpecialTable = [...]rune{
	' ', '◆', '▒', '␉', '␌', '␍', '␊', '°',
	'±', '␤', '␋', '┘', '┐', '┌', '└', '┼',
	'⎺', '⎻', '⎼', '⎽', '├', '┤', '┴', '┬',
	'│', '≤', '≥', 'π', '≠', '£', '·', '▒',
}

func decSpecial(r rune) (rune, bool) {
	if r < 0x5f || r > 0x7e {
		return 0, false
	}
	return decSpecialTable[r-0x5f], true
}

// Map translates rune r through the charset. Only ASCII is translated.
func (c Charset) Map(r rune) rune {
	if r < 0x20 || r > 0x7e {
		return r
	}
	switch c {
	case CharsetDECSpecial:
		if m, ok := decSpecial(r); ok {
			return m
		}
	case CharsetUK:
		if r == '#' {
			return '£'
		}
	}
	return r
}
