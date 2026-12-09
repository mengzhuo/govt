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

func decSpecial(r rune) (rune, bool) {
	switch r {
	case 0x5f:
		return ' ', true
	case 0x60:
		return '◆', true
	case 0x61:
		return '▒', true
	case 0x62:
		return '␉', true
	case 0x63:
		return '␌', true
	case 0x64:
		return '␍', true
	case 0x65:
		return '␊', true
	case 0x66:
		return '°', true
	case 0x67:
		return '±', true
	case 0x68:
		return '␤', true
	case 0x69:
		return '␋', true
	case 0x6a:
		return '┘', true
	case 0x6b:
		return '┐', true
	case 0x6c:
		return '┌', true
	case 0x6d:
		return '└', true
	case 0x6e:
		return '┼', true
	case 0x6f:
		return '⎺', true
	case 0x70:
		return '⎻', true
	case 0x71:
		return '⎼', true
	case 0x72:
		return '⎽', true
	case 0x73:
		return '├', true
	case 0x74:
		return '┤', true
	case 0x75:
		return '┴', true
	case 0x76:
		return '┬', true
	case 0x77:
		return '│', true
	case 0x78:
		return '≤', true
	case 0x79:
		return '≥', true
	case 0x7a:
		return 'π', true
	case 0x7b:
		return '≠', true
	case 0x7c:
		return '£', true
	case 0x7d:
		return '·', true
	case 0x7e:
		return '▒', true
	}
	return 0, false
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
