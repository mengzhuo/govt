package govt

// Page is a window of terminal rows with a stable serial.
type Page struct {
	Serial uint64
	Start  int
	End    int
	Cols   int
}

// Rows returns the number of rows in the page.
func (p Page) Rows() int { return p.End - p.Start }

// PageList is the page metadata for a screen.
type PageList struct {
	Pages      []Page
	PageRows   int
	nextSerial uint64
}

// Pages splits the screen history into fixed-capacity pages.
func (s *Screen) lockedPages() PageList {
	const capacity = 40
	total := s.lockedHistoryLen()
	n := (total + capacity - 1) / capacity
	if n == 0 {
		n = 1
	}
	out := PageList{PageRows: capacity, nextSerial: s.pageSerial}
	for i := 0; i < n; i++ {
		start := i * capacity
		end := start + capacity
		if end > total {
			end = total
		}
		out.Pages = append(out.Pages, Page{
			Serial: s.pageSerial + uint64(i) + 1,
			Start:  start,
			End:    end,
			Cols:   s.cols,
		})
	}
	return out
}

// Pin identifies a cell inside a page generation.
type Pin struct {
	Serial uint64
	Row    int
	Col    int
}

// PinAt returns a pin for a history cell.
func (s *Screen) lockedPinAt(row, col int) Pin {
	pages := s.lockedPages()
	for _, p := range pages.Pages {
		if row >= p.Start && row < p.End {
			return Pin{Serial: p.Serial, Row: row, Col: col}
		}
	}
	return Pin{}
}

// Valid reports whether the pin still refers to the same screen generation.
func (s *Screen) lockedValid(p Pin) bool {
	if p.Serial == 0 {
		return false
	}
	for _, page := range s.lockedPages().Pages {
		if page.Serial == p.Serial {
			return p.Row >= page.Start && p.Row < page.End && p.Col >= 0 && p.Col < page.Cols
		}
	}
	return false
}
