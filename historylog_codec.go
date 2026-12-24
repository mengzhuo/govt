package govt

import (
	"unicode/utf8"

	"github.com/mengzhuo/govt/internal/historylog"
)

// historyRowCodec owns reusable encoding scratch. Decoding always creates a
// new dense row; cache eviction never clears or reuses a returned row's cells.
type historyRowCodec struct {
	text  []byte
	spans []historylog.Span
}

func historyStyle(s Style) historylog.Style {
	return historylog.Style{
		FG:             s.FG,
		BG:             s.BG,
		UnderlineColor: s.UnderlineColor,
		Attrs:          uint16(s.Attrs),
	}
}

func rowHistoryMeta(row Row) historylog.Meta {
	return historylog.Meta{
		ID:      row.ID,
		Gen:     row.Gen,
		Columns: len(row.Cells),
		Wrapped: row.Wrapped,
		Styled:  row.Styled,
		Blank:   row.Blank,
		Dirty:   row.Dirty,
		HasWide: row.HasWide,
		Prompt:  historylog.PromptKind(row.Prompt),
	}
}

func rowFromHistoryMeta(meta historylog.Meta, cells []Cell) Row {
	return Row{
		Cells:   cells,
		ID:      meta.ID,
		Gen:     meta.Gen,
		Wrapped: meta.Wrapped,
		Styled:  meta.Styled,
		Blank:   meta.Blank,
		Dirty:   meta.Dirty,
		Prompt:  SemanticPromptKind(meta.Prompt),
		HasWide: meta.HasWide,
	}
}

func historySpanCell(span historylog.Span) Cell {
	return Cell{
		Style: Style{
			FG:             span.Style.FG,
			BG:             span.Style.BG,
			UnderlineColor: span.Style.UnderlineColor,
			Attrs:          Attr(span.Style.Attrs),
		},
		Link:      span.Link,
		Semantic:  SemanticContent(span.Semantic),
		Protected: span.Protected,
		Wide:      span.Flags&historylog.SpanWide != 0,
		Cont:      span.Flags&historylog.SpanCont != 0,
	}
}

func implicitHistoryContinuation(lead Cell) Cell {
	return Cell{Style: lead.Style, Link: lead.Link, Cont: true}
}

func sameHistorySpan(span historylog.Span, cell Cell, flags historylog.SpanFlags) bool {
	return span.Style == historyStyle(cell.Style) &&
		span.Link == cell.Link &&
		span.Semantic == uint8(cell.Semantic) &&
		span.Protected == cell.Protected &&
		span.Flags == flags
}

func (c *historyRowCodec) emit(cell Cell, flags historylog.SpanFlags, columns int) {
	start := len(c.text)
	c.text = utf8.AppendRune(c.text, cell.Rune)
	if cell.Combining.Len() != 0 {
		flags |= historylog.SpanCombining
		for _, r := range cell.CombiningRunes() {
			c.text = utf8.AppendRune(c.text, r)
		}
	}
	byteLen := len(c.text) - start
	if len(c.spans) != 0 && flags&historylog.SpanCombining == 0 {
		last := &c.spans[len(c.spans)-1]
		if sameHistorySpan(*last, cell, flags) &&
			uint64(last.ByteOff)+uint64(last.ByteLen) == uint64(start) {
			last.ByteLen += uint32(byteLen)
			last.Columns += uint32(columns)
			return
		}
	}
	c.spans = append(c.spans, historylog.Span{
		Style:     historyStyle(cell.Style),
		Link:      cell.Link,
		ByteOff:   uint32(start),
		ByteLen:   uint32(byteLen),
		Columns:   uint32(columns),
		Semantic:  uint8(cell.Semantic),
		Flags:     flags,
		Protected: cell.Protected,
	})
}

func (c *historyRowCodec) emitBlank(cell Cell, flags historylog.SpanFlags) {
	if len(c.spans) != 0 {
		last := &c.spans[len(c.spans)-1]
		if last.ByteLen == 0 && sameHistorySpan(*last, cell, flags) &&
			uint64(last.ByteOff)+uint64(last.ByteLen) == uint64(len(c.text)) {
			last.Columns++
			return
		}
	}
	c.spans = append(c.spans, historylog.Span{
		Style:     historyStyle(cell.Style),
		Link:      cell.Link,
		ByteOff:   uint32(len(c.text)),
		Columns:   1,
		Semantic:  uint8(cell.Semantic),
		Flags:     flags,
		Protected: cell.Protected,
	})
}

func (c *historyRowCodec) encode(row Row) historylog.Meta {
	c.text = c.text[:0]
	if cap(c.text) < len(row.Cells) {
		c.text = make([]byte, 0, len(row.Cells))
	}
	c.spans = c.spans[:0]

	end := len(row.Cells)
	for end > 0 && row.Cells[end-1] == (Cell{}) {
		end--
	}
	for x := 0; x < end; x++ {
		cell := row.Cells[x]
		switch {
		case cell.Wide && !cell.Cont && cell.Combining.Len() == 0 &&
			x+1 < end && row.Cells[x+1] == implicitHistoryContinuation(cell):
			c.emit(cell, historylog.SpanWide|historylog.SpanCont, 2)
			x++
		case cell.Rune == 0 && cell.Combining.Len() == 0 && !cell.Wide && !cell.Cont:
			c.emitBlank(cell, historylog.SpanStyleOnlyBlank)
		case cell.Rune == 0 && cell.Combining.Len() == 0 && cell.Cont && !cell.Wide:
			c.emitBlank(cell, historylog.SpanCont)
		case cell.Wide && !cell.Cont:
			c.emit(cell, historylog.SpanWide, 1)
		case cell.Cont && !cell.Wide:
			c.emit(cell, historylog.SpanCont, 1)
		case cell.Wide && cell.Cont:
			c.emit(cell, historylog.SpanWide|historylog.SpanCont, 1)
		default:
			c.emit(cell, 0, 1)
		}
	}
	return rowHistoryMeta(row)
}

func (c *historyRowCodec) append(log *historylog.Log, row Row) error {
	meta := c.encode(row)
	return log.AppendLineBytes(c.text, meta, c.spans)
}

func (c *historyRowCodec) replace(log *historylog.Log, i int, row Row) error {
	meta := c.encode(row)
	return log.ReplaceLine(i, string(c.text), meta, c.spans)
}

func decodeHistoryTextCell(text string, cell Cell, combining bool) Cell {
	if len(text) == 0 {
		return cell
	}
	r, size := utf8.DecodeRuneInString(text)
	cell.Rune = r
	if !combining {
		return cell
	}
	text = text[size:]
	var runes [MaxGraphemeLen]rune
	n := 0
	for len(text) != 0 {
		r, size = utf8.DecodeRuneInString(text)
		if n < len(runes) {
			runes[n] = r
			n++
		}
		text = text[size:]
	}
	cell.Combining = NewGrapheme(runes[:n]...)
	return cell
}

func decodeHistoryRow(log *historylog.Log, i int) Row {
	return decodeHistoryRowInto(log, i, nil)
}

// decodeHistoryRowInto decodes into dst when it has room, avoiding a fresh
// allocation. dst must not alias cells still visible on the active screen.
func decodeHistoryRowInto(log *historylog.Log, i int, dst []Cell) Row {
	meta := log.LineMeta(i)
	if cap(dst) < meta.Columns {
		dst = make([]Cell, meta.Columns)
	} else {
		dst = dst[:meta.Columns]
	}
	row := rowFromHistoryMeta(meta, dst)
	text := log.LineText(i)
	spans := log.LineSpans(i)
	if len(spans) == 0 {
		for x := range len(text) {
			row.Cells[x].Rune = rune(text[x])
		}
		return row
	}

	column := 0
	for _, span := range spans {
		part := text[span.ByteOff : span.ByteOff+span.ByteLen]
		base := historySpanCell(span)
		switch {
		case span.Flags&historylog.SpanStyleOnlyBlank != 0:
			for range span.Columns {
				row.Cells[column] = base
				column++
			}
		case span.Flags&(historylog.SpanWide|historylog.SpanCont) == historylog.SpanWide|historylog.SpanCont && span.Columns > 1:
			for range span.Columns / 2 {
				lead := decodeHistoryTextCell(part, base, false)
				lead.Wide, lead.Cont = true, false
				row.Cells[column] = lead
				row.Cells[column+1] = implicitHistoryContinuation(lead)
				column += 2
				if len(part) != 0 {
					_, size := utf8.DecodeRuneInString(part)
					part = part[size:]
				}
			}
		case span.ByteLen == 0:
			for range span.Columns {
				row.Cells[column] = base
				column++
			}
		case span.Flags&historylog.SpanCombining != 0:
			row.Cells[column] = decodeHistoryTextCell(part, base, true)
			column++
		default:
			for range span.Columns {
				cell := decodeHistoryTextCell(part, base, false)
				row.Cells[column] = cell
				column++
				if len(part) != 0 {
					_, size := utf8.DecodeRuneInString(part)
					part = part[size:]
				}
			}
		}
	}
	return row
}
