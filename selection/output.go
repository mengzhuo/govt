package selection

import "github.com/mengzhuo/govt"

// SelectOutput selects the contiguous output block around p.
func SelectOutput(term govt.HistoryReader, p Point) *Selection {
	row := term.HistoryRow(p.Row)
	if p.Col < 0 || p.Col >= len(row.Cells) || row.Cells[p.Col].Semantic != govt.SemanticOutput {
		return nil
	}
	hasOutput := func(y int) bool {
		for _, c := range term.HistoryRow(y).Cells {
			if c.Rune != 0 && c.Semantic == govt.SemanticOutput {
				return true
			}
		}
		return false
	}
	startRow, endRow := p.Row, p.Row
	for startRow > 0 && hasOutput(startRow-1) {
		startRow--
	}
	for endRow+1 < term.HistoryLen() && hasOutput(endRow+1) {
		endRow++
	}
	startCol := -1
	for x, c := range term.HistoryRow(startRow).Cells {
		if c.Rune != 0 && c.Semantic == govt.SemanticOutput {
			startCol = x
			break
		}
	}
	endCol := -1
	for x, c := range term.HistoryRow(endRow).Cells {
		if c.Rune != 0 && c.Semantic == govt.SemanticOutput {
			endCol = x
		}
	}
	if startCol < 0 || endCol < 0 {
		return nil
	}
	s := NewAt(term, Point{Row: startRow, Col: startCol})
	s.ExtendAt(term, Point{Row: endRow, Col: endCol})
	return s
}
