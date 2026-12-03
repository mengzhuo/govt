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

// Map translates rune r through the charset. Only ASCII is translated.
func (c Charset) Map(r rune) rune {
	if r < 0x20 || r > 0x7e {
		return r
	}
	switch c {
	case CharsetDECSpecial:
		if m, ok := decSpecialGraphics[r]; ok {
			return m
		}
	case CharsetUK:
		if r == '#' {
			return '£'
		}
	}
	return r
}

var decSpecialGraphics = map[rune]rune{
	0x5f: ' ',
	0x60: '◆', // ◆
	0x61: '▒', // ▒
	0x62: '␉', // ␉
	0x63: '␌', // ␌
	0x64: '␍', // ␍
	0x65: '␊', // ␊
	0x66: '°', // °
	0x67: '±', // ±
	0x68: '␤', // ␤
	0x69: '␋', // ␋
	0x6a: '┘', // ┘
	0x6b: '┐', // ┐
	0x6c: '┌', // ┌
	0x6d: '└', // └
	0x6e: '┼', // ┼
	0x6f: '⎺', // ⎺
	0x70: '⎻', // ⎻
	0x71: '⎼', // ⎼
	0x72: '⎽', // ⎽
	0x73: '├', // ├
	0x74: '┤', // ┤
	0x75: '┴', // ┴
	0x76: '┬', // ┬
	0x77: '│', // │
	0x78: '≤', // ≤
	0x79: '≥', // ≥
	0x7a: 'π', // π
	0x7b: '≠', // ≠
	0x7c: '£', // £
	0x7d: '·', // ·
	0x7e: '▒', // ▒
}
