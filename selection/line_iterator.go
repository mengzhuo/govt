package selection

import "github.com/mengzhuo/govt"

// LineIterator walks logical lines in terminal history.
type LineIterator struct {
	term govt.HistoryReader
	row  int
}

// NewLineIterator returns an iterator starting at the first history row.
func NewLineIterator(term govt.HistoryReader) *LineIterator {
	return &LineIterator{term: term}
}

// Next returns the next logical line selection, or nil at the end.
func (it *LineIterator) Next() *Selection {
	term, release := scopedHistory(it.term)
	defer release()
	n := term.HistoryLen()
	for it.row < n {
		start := it.row
		end := start
		for end+1 < n && rowWrapped(term, end) {
			end++
		}
		last := -1
		for y := end; y >= start && last < 0; y-- {
			cells := rowCells(term, y)
			for x := len(cells) - 1; x >= 0; x-- {
				if cells[x].Rune != 0 {
					last = x
					end = y
					break
				}
			}
		}
		it.row = end + 1
		if last < 0 {
			continue
		}
		s := NewAt(term, Point{Row: start, Col: 0})
		s.ExtendAt(term, Point{Row: end, Col: last})
		return s
	}
	return nil
}
