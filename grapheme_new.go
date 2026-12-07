package govt

// NewGrapheme builds a Grapheme from combining runes, truncating at the cap.
func NewGrapheme(rs ...rune) *Grapheme {
	if len(rs) == 0 {
		return nil
	}
	if len(rs) > MaxGraphemeLen {
		rs = rs[:MaxGraphemeLen]
	}
	g := &Grapheme{}
	for _, r := range rs {
		g.runes[g.n] = r
		g.n++
	}
	return g
}
