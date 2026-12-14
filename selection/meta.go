package selection

import "github.com/mengzhuo/govt"

type rowMeta interface {
	HistoryRowLen(int) int
	HistoryRowWrapped(int) bool
}

type rowRefReader interface {
	HistoryRowRef(int) govt.RowView
}

func rowLen(term govt.HistoryReader, row int) int {
	if m, ok := term.(rowMeta); ok {
		return m.HistoryRowLen(row)
	}
	return len(rowCells(term, row))
}

func rowWrapped(term govt.HistoryReader, row int) bool {
	if m, ok := term.(rowMeta); ok {
		return m.HistoryRowWrapped(row)
	}
	return term.HistoryRow(row).Wrapped
}

// rowCells returns the cells of a history row for immediate read-only use.
// When the reader supports HistoryRowRef the slice aliases its storage and
// must not be retained or modified.
func rowCells(term govt.HistoryReader, row int) []govt.Cell {
	if r, ok := term.(rowRefReader); ok {
		return r.HistoryRowRef(row).Cells
	}
	return term.HistoryRow(row).Cells
}
