package govt

// MaxParams is the maximum number of parameters the parser retains for one
// CSI or DCS sequence. Extra parameters are dropped.
const MaxParams = 24

// CSIParams holds the parameters of a CSI or DCS sequence. Parameters that
// were omitted (e.g. the middle value of "CSI 1;;3H") read as zero.
//
// A pointer to CSIParams is only valid for the duration of a Handler call.
type CSIParams struct {
	V   [MaxParams]uint16
	N   int
	Sep uint32 // bit i set: parameter i is followed by ':' instead of ';'
}

// Len returns the number of parameters.
func (p *CSIParams) Len() int { return p.N }

// Get returns parameter i, or def if it was omitted.
func (p *CSIParams) Get(i int, def uint16) uint16 {
	if i < 0 || i >= p.N {
		return def
	}
	return p.V[i]
}

// At returns parameter i exactly as parsed.
func (p *CSIParams) At(i int) uint16 {
	if i < 0 || i >= p.N {
		return 0
	}
	return p.V[i]
}

// ColonAfter reports whether parameter i is followed by a colon separator.
func (p *CSIParams) ColonAfter(i int) bool {
	return i >= 0 && i < 32 && p.Sep&(1<<uint(i)) != 0
}

func (p *CSIParams) clear() {
	p.N = 0
	p.Sep = 0
}
