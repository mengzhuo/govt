package selection

import "github.com/mengzhuo/govt"

type rowMeta interface {
	HistoryRowLen(int) int
	HistoryRowWrapped(int) bool
}

func rowLen(term govt.HistoryReader, row int) int {
	if m, ok := term.(rowMeta); ok {
		return m.HistoryRowLen(row)
	}
	return len(term.HistoryRow(row).Cells)
}

func rowWrapped(term govt.HistoryReader, row int) bool {
	if m, ok := term.(rowMeta); ok {
		return m.HistoryRowWrapped(row)
	}
	return term.HistoryRow(row).Wrapped
}
