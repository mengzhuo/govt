package govt

// Attr is a bitset of text attributes.
type Attr uint16

// Text attributes. The underline style is encoded in the underline bits as a
// small enum; use Style.Underline and Style.SetUnderline to access it.
const (
	AttrBold Attr = 1 << iota
	AttrFaint
	AttrItalic
	AttrBlink
	AttrRapidBlink
	AttrReverse
	AttrConceal
	AttrStrike
	AttrOverline

	// Underline bits hold an UnderlineStyle value (shifted by
	// underlineShift). The AttrUnderline mask covers all of them.
	attrUnderline0
	attrUnderline1
	attrUnderline2

	AttrUnderline = attrUnderline0 | attrUnderline1 | attrUnderline2
)

const underlineShift = 9

// UnderlineStyle is the shape of an underline.
type UnderlineStyle uint8

const (
	UnderlineNone UnderlineStyle = iota
	UnderlineSingle
	UnderlineDouble
	UnderlineCurly
	UnderlineDotted
	UnderlineDashed
)

// Style describes how a cell is drawn.
//
// The zero value is the default style.
type Style struct {
	FG             Color
	BG             Color
	UnderlineColor Color
	Attrs          Attr
}

// Underline returns the underline style of s.
func (s Style) Underline() UnderlineStyle {
	return UnderlineStyle((s.Attrs & AttrUnderline) >> underlineShift)
}

// SGR returns the style encoded as an SGR sequence without the leading ESC[,
// for example "0;1;31m".
func (s Style) SGR() string { return sgrString(s) }

// Has reports whether all attributes in a are set.
func (s Style) Has(a Attr) bool { return s.Attrs&a == a }

// SetUnderline replaces the underline style of s.
func (s *Style) SetUnderline(u UnderlineStyle) {
	s.Attrs &^= AttrUnderline
	s.Attrs |= Attr(u&7) << underlineShift
}

// ResetUnderline removes any underline.
func (s *Style) ResetUnderline() { s.Attrs &^= AttrUnderline }

// IsDefault reports whether s draws with default colors and no attributes.
func (s Style) IsDefault() bool { return s == Style{} }
