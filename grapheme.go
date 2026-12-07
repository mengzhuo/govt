package govt

// MaxGraphemeLen is the maximum number of combining runes stored per cell.
const MaxGraphemeLen = 8

// Grapheme is the immutable combining-rune payload of a Cell. Cells share
// Grapheme values; mutations clone first.
type Grapheme struct {
	runes [MaxGraphemeLen]rune
	n     uint8
}

// Len returns the number of combining runes.
func (g *Grapheme) Len() int {
	if g == nil {
		return 0
	}
	return int(g.n)
}

// At returns combining rune i.
func (g *Grapheme) At(i int) rune {
	if g == nil || i < 0 || i >= int(g.n) {
		return 0
	}
	return g.runes[i]
}

// Runes returns the combining runes. The slice aliases g and must not be
// modified.
func (g *Grapheme) Runes() []rune {
	if g == nil {
		return nil
	}
	return g.runes[:g.n]
}

// Clone returns an independent copy.
func (g *Grapheme) Clone() *Grapheme {
	if g == nil {
		return nil
	}
	c := *g
	return &c
}

// Append returns a new Grapheme with r appended, or nil if the cell is full.
func (g *Grapheme) Append(r rune) *Grapheme {
	if g != nil && int(g.n) >= MaxGraphemeLen {
		return g
	}
	c := &Grapheme{}
	if g != nil {
		*c = *g
	}
	c.runes[c.n] = r
	c.n++
	return c
}

// CombiningLen returns the number of combining runes.
func (c Cell) CombiningLen() int { return c.Combining.Len() }

// CombiningAt returns combining rune i.
func (c Cell) CombiningAt(i int) rune { return c.Combining.At(i) }

// CombiningRunes returns the combining runes without copying.
func (c Cell) CombiningRunes() []rune { return c.Combining.Runes() }

// AppendCombining appends r with copy-on-write.
func (c *Cell) AppendCombining(r rune) {
	if c.Combining.Len() >= MaxGraphemeLen {
		return
	}
	c.Combining = c.Combining.Append(r)
}

// SetCombiningAt replaces combining rune i with r, cloning first.
func (c *Cell) SetCombiningAt(i int, r rune) {
	if i < 0 || i >= c.Combining.Len() {
		return
	}
	g := c.Combining.Clone()
	g.runes[i] = r
	c.Combining = g
}
