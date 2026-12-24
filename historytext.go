package govt

import (
	"unicode/utf8"
	"unsafe"

	"github.com/mengzhuo/govt/internal/historylog"
)

// appendHistoryRowText appends the same text rowText would produce for a
// decoded row, without materialising []Cell. It trims trailing blank cells
// (style-only blanks and continuations) exactly as rowText does.
func appendHistoryRowText(dst []byte, log *historylog.Log, row int) []byte {
	spans := log.LineSpans(row)
	text := log.LineTextBytes(row)
	if len(spans) == 0 {
		return append(dst, text...)
	}
	contentEnd := len(dst)
	for _, span := range spans {
		part := text[int(span.ByteOff) : int(span.ByteOff)+int(span.ByteLen)]
		columns := int(span.Columns)
		flags := span.Flags
		if flags&historylog.SpanStyleOnlyBlank != 0 {
			for range columns {
				dst = append(dst, ' ')
			}
			continue
		}
		if flags&historylog.SpanCont != 0 && flags&historylog.SpanWide == 0 {
			continue
		}
		if flags&historylog.SpanWide != 0 && flags&historylog.SpanCont != 0 {
			if columns <= 1 {
				continue
			}
			for range columns / 2 {
				r, size := utf8.DecodeRune(part)
				if size == 0 {
					break
				}
				if r == 0 {
					dst = append(dst, ' ')
				} else {
					dst = append(dst, part[:size]...)
					contentEnd = len(dst)
				}
				part = part[size:]
			}
			continue
		}
		if flags&historylog.SpanCombining != 0 {
			r, _ := utf8.DecodeRune(part)
			if r == 0 {
				dst = append(dst, ' ')
			} else {
				dst = append(dst, part...)
				contentEnd = len(dst)
			}
			continue
		}
		for range columns {
			r, size := utf8.DecodeRune(part)
			if size == 0 {
				break
			}
			if r == 0 {
				dst = append(dst, ' ')
			} else {
				dst = append(dst, part[:size]...)
				contentEnd = len(dst)
			}
			part = part[size:]
		}
	}
	return dst[:contentEnd]
}

// historyRowText returns one decoded history row as text, matching rowText
// without materialising []Cell. The string owns its bytes.
func historyRowText(log *historylog.Log, row int) string {
	n := historyRowTextLen(log, row)
	if n == 0 {
		return ""
	}
	buf := make([]byte, n)
	buf = appendHistoryRowText(buf[:0], log, row)
	return unsafe.String(unsafe.SliceData(buf), len(buf))
}

// historyRowTextLen is the allocation-free length counterpart to
// appendHistoryRowText. It returns the same trimmed text length.
func historyRowTextLen(log *historylog.Log, row int) int {
	spans := log.LineSpans(row)
	text := log.LineTextBytes(row)
	if len(spans) == 0 {
		return len(text)
	}
	total, contentEnd := 0, 0
	for _, span := range spans {
		part := text[int(span.ByteOff) : int(span.ByteOff)+int(span.ByteLen)]
		columns := int(span.Columns)
		flags := span.Flags
		if flags&historylog.SpanStyleOnlyBlank != 0 {
			total += columns
			continue
		}
		if flags&historylog.SpanCont != 0 && flags&historylog.SpanWide == 0 {
			continue
		}
		if flags&historylog.SpanWide != 0 && flags&historylog.SpanCont != 0 {
			if columns <= 1 {
				continue
			}
			for range columns / 2 {
				r, size := utf8.DecodeRune(part)
				if size == 0 {
					break
				}
				if r == 0 {
					total++
				} else {
					total += size
					contentEnd = total
				}
				part = part[size:]
			}
			continue
		}
		if flags&historylog.SpanCombining != 0 {
			r, _ := utf8.DecodeRune(part)
			if r == 0 {
				total++
			} else {
				total += len(part)
				contentEnd = total
			}
			continue
		}
		for range columns {
			r, size := utf8.DecodeRune(part)
			if size == 0 {
				break
			}
			if r == 0 {
				total++
			} else {
				total += size
				contentEnd = total
			}
			part = part[size:]
		}
	}
	return contentEnd
}

// historyCellFromLog decodes a single cell from the history log, skipping the
// rest of the row. The returned Combining pointer, when present, is freshly
// allocated for this call.
func historyCellFromLog(log *historylog.Log, row, col int) Cell {
	meta := log.LineMeta(row)
	if col < 0 || col >= meta.Columns {
		return Cell{}
	}
	text := log.LineTextBytes(row)
	spans := log.LineSpans(row)
	if len(spans) == 0 {
		if col >= len(text) {
			return Cell{}
		}
		return Cell{Rune: rune(text[col])}
	}
	column := 0
	for _, span := range spans {
		columns := int(span.Columns)
		if col >= column+columns {
			column += columns
			continue
		}
		idx := col - column
		part := text[int(span.ByteOff) : int(span.ByteOff)+int(span.ByteLen)]
		base := historySpanCell(span)
		flags := span.Flags
		if flags&historylog.SpanStyleOnlyBlank != 0 {
			return base
		}
		if flags&(historylog.SpanWide|historylog.SpanCont) == historylog.SpanWide|historylog.SpanCont && columns > 1 {
			for range idx / 2 {
				_, size := utf8.DecodeRune(part)
				if size == 0 {
					return base
				}
				part = part[size:]
			}
			lead := decodeHistoryTextCell(part, base, false)
			lead.Wide, lead.Cont = true, false
			if idx%2 == 1 {
				return implicitHistoryContinuation(lead)
			}
			return lead
		}
		if span.ByteLen == 0 {
			return base
		}
		if flags&historylog.SpanCombining != 0 {
			return decodeHistoryTextCell(part, base, true)
		}
		for range idx {
			_, size := utf8.DecodeRune(part)
			if size == 0 {
				return base
			}
			part = part[size:]
		}
		return decodeHistoryTextCell(part, base, false)
	}
	return Cell{}
}
