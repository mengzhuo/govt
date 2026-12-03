package govt

// Cell is one character cell on the screen.
//
// A cell may hold a base rune plus zero or more combining runes. A wide
// character occupies two cells: the leading cell has Wide set, and the cell
// to its right has Cont set.
type SemanticContent uint8

const (
	SemanticNone SemanticContent = iota
	SemanticPrompt
	SemanticInput
	SemanticOutput
)

type Cell struct {
	Rune      rune
	Combining []rune
	Style     Style
	// Link is the active OSC 8 hyperlink id, or zero.
	Link     uint32
	Semantic SemanticContent
	// Protected marks the cell as protected by DECSCA.
	Protected bool
	// Wide marks the leading cell of a double-width character.
	Wide bool
	// Cont marks the trailing cell of a double-width character.
	Cont bool
}

// IsBlank reports whether the cell holds no visible character.
func (c Cell) IsBlank() bool { return c.Rune == 0 && !c.Cont }

// Text returns the cell contents as a string, including combining runes.
func (c Cell) Text() string {
	if c.Cont {
		return ""
	}
	if len(c.Combining) == 0 {
		if c.Rune == 0 {
			return " "
		}
		return string(c.Rune)
	}
	buf := make([]rune, 0, 1+len(c.Combining))
	buf = append(buf, c.Rune)
	buf = append(buf, c.Combining...)
	return string(buf)
}

// Reset clears the cell, preserving its style, and returns it.
func (c Cell) Reset(style Style) Cell {
	return Cell{Style: style}
}
