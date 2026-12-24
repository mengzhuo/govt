// Package historylog stores terminal history as chunked UTF-8 text and
// compact line metadata.
package historylog

import (
	"errors"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/mengzhuo/govt/color"
)

// ChunkSize is the capacity of each text chunk.
const ChunkSize = 64 << 10

var (
	// ErrInvalidUTF8 reports text that is not valid UTF-8.
	ErrInvalidUTF8 = errors.New("historylog: invalid UTF-8 text")
	// ErrInvalidColumns reports a negative terminal column count.
	ErrInvalidColumns = errors.New("historylog: negative column count")
	// ErrInvalidSpan reports missing, unordered, or inconsistent span runs.
	ErrInvalidSpan = errors.New("historylog: invalid span runs")
	// ErrInvalidLine reports a line index outside the retained history.
	ErrInvalidLine = errors.New("historylog: invalid line index")
)

// PromptKind is the semantic prompt state associated with a line. Its values
// deliberately match govt's prompt kinds, without importing the govt root
// package and creating an import cycle.
type PromptKind uint8

const (
	PromptNone PromptKind = iota
	PromptStart
	PromptContinuation
)

// Style is the compact, comparable style value stored by a Span. The color
// values and attribute bit layout can be mapped directly to govt Style by an
// adapter.
type Style struct {
	FG             color.Color
	BG             color.Color
	UnderlineColor color.Color
	Attrs          uint16
}

// SpanFlags records cell-decoding information that UTF-8 text alone cannot
// preserve. Wide and Cont together describe repeated wide lead/continuation
// pairs; separately they describe individual lead or continuation cells.
type SpanFlags uint8

const (
	// SpanWide marks a run containing wide-character leading cells.
	SpanWide SpanFlags = 1 << iota
	// SpanCont marks wide-character continuation cells. A complete wide run
	// carries SpanWide|SpanCont; a continuation-only run has no text bytes.
	SpanCont
	// SpanCombining marks text containing combining runes or grapheme
	// sequences that must remain attached to their base character.
	SpanCombining
	// SpanStyleOnlyBlank represents zero-rune blank cells with no UTF-8 bytes.
	SpanStyleOnlyBlank
)

const spanFlagsMask = SpanWide | SpanCont | SpanCombining | SpanStyleOnlyBlank

// Span is one line-relative decoding and style run. ByteOff and ByteLen cover
// UTF-8 text; Columns counts terminal cells. Synthetic continuation and
// style-only blank runs have ByteLen == 0. Runs must cover every text byte and
// every column in order. Plain ASCII with the default style omits spans
// entirely.
type Span struct {
	Style     Style
	Link      uint32
	ByteOff   uint32
	ByteLen   uint32
	Columns   uint32
	Semantic  uint8
	Flags     SpanFlags
	Protected bool
}

// Meta is the renderer-visible line metadata. AppendLine always sets
// LogicalBytes to len(text); all other fields are retained as supplied.
type Meta struct {
	ID           uint64
	Gen          uint64
	Columns      int
	LogicalBytes int
	Wrapped      bool
	Styled       bool
	Blank        bool
	Dirty        bool
	HasWide      bool
	Prompt       PromptKind
}

type lineReplacement struct {
	text  string
	spans []Span
}

type line struct {
	meta        Meta
	replacement *lineReplacement
	start       uint64
	end         uint64
	spanStart   int
	spanEnd     int
}

type chunk struct {
	base uint64
	data []byte
}

// Log is a front-trimmable sequence of lines backed by fixed-capacity text
// chunks. Its zero value is ready to use. Log does not synchronize access;
// callers must serialize mutation and reads, including borrowed LineSpans
// views.
type Log struct {
	chunks      []chunk
	firstChunk  int
	spare       []byte
	lines       []line
	head        int
	count       int
	spans       []Span
	spanHead    int
	nextOffset  uint64
	logicalSize int
}

// New returns an empty Log.
func New() *Log { return new(Log) }

// AppendLine appends text and copies spans into log-owned shared storage.
// The caller may immediately reuse the input span slice. A line without
// spans must be ASCII and use the default style. Columns not covered by text
// or spans are implicit default blank cells. Validation failure leaves the
// log unchanged.
func (l *Log) AppendLine(text string, meta Meta, spans []Span) error {
	if !utf8.ValidString(text) {
		return ErrInvalidUTF8
	}
	if meta.Columns < 0 {
		return ErrInvalidColumns
	}
	if err := validateSpans(text, meta.Columns, spans); err != nil {
		return err
	}

	start := l.nextOffset
	l.appendText(text)
	l.appendRecord(len(text), meta, spans, start)
	return nil
}

// AppendLineBytes is AppendLine for a reusable byte buffer. Text and spans
// are copied before it returns, so the caller may reuse both immediately.
func (l *Log) AppendLineBytes(text []byte, meta Meta, spans []Span) error {
	if len(spans) == 0 {
		// Without spans every text byte must be ASCII. Most rows take this
		// path; validate once and append directly instead of scanning the
		// text again in utf8.Valid and validateSpans.
		for _, b := range text {
			if b >= utf8.RuneSelf {
				if !utf8.Valid(text) {
					return ErrInvalidUTF8
				}
				return ErrInvalidSpan
			}
		}
		if meta.Columns < 0 {
			return ErrInvalidColumns
		}
		if meta.Columns < len(text) {
			return ErrInvalidSpan
		}
		start := l.nextOffset
		l.appendBytes(text)
		l.appendRecord(len(text), meta, spans, start)
		return nil
	}
	if !utf8.Valid(text) {
		return ErrInvalidUTF8
	}
	if meta.Columns < 0 {
		return ErrInvalidColumns
	}
	if err := validateSpans(text, meta.Columns, spans); err != nil {
		return err
	}

	start := l.nextOffset
	l.appendBytes(text)
	l.appendRecord(len(text), meta, spans, start)
	return nil
}

func (l *Log) appendRecord(textLen int, meta Meta, spans []Span, start uint64) {
	meta.LogicalBytes = textLen
	rec := line{
		meta:      meta,
		start:     start,
		end:       l.nextOffset,
		spanStart: len(l.spans),
	}
	l.spans = append(l.spans, spans...)
	rec.spanEnd = len(l.spans)
	l.pushLine(rec)
	l.logicalSize += textLen
}

// AppendASCIIBytes appends a validated default-style ASCII line without span
// metadata. The caller guarantees that text is ASCII, meta.Columns is large
// enough for the decoded row, and no spans are needed.
func (l *Log) AppendASCIIBytes(text []byte, meta Meta) {
	start := l.nextOffset
	l.appendBytes(text)
	l.appendRecord(len(text), meta, nil, start)
}

// LineText returns a copy of line i's UTF-8 text. It returns "" for an empty
// line or an out-of-range index; use Len to distinguish those cases.
func (l *Log) LineText(i int) string {
	rec, ok := l.line(i)
	if !ok {
		return ""
	}
	if rec.replacement != nil {
		return rec.replacement.text
	}
	if rec.start == rec.end {
		return ""
	}

	size := int(rec.end - rec.start)
	chunkIndex := l.findChunk(rec.start)
	c := &l.chunks[chunkIndex]
	off := int(rec.start - c.base)
	if off+size <= len(c.data) {
		return string(c.data[off : off+size])
	}

	var text strings.Builder
	text.Grow(size)
	pos := rec.start
	remaining := size
	for remaining > 0 {
		c = &l.chunks[chunkIndex]
		off = int(pos - c.base)
		n := min(remaining, len(c.data)-off)
		text.Write(c.data[off : off+n])
		pos += uint64(n)
		remaining -= n
		chunkIndex++
	}
	return text.String()
}

// AppendLineTo appends line i's UTF-8 text to dst without an intermediate
// string. It returns dst unchanged for an empty or out-of-range line.
func (l *Log) AppendLineTo(dst []byte, i int) []byte {
	rec, ok := l.line(i)
	if !ok {
		return dst
	}
	if rec.replacement != nil {
		return append(dst, rec.replacement.text...)
	}
	if rec.start == rec.end {
		return dst
	}
	pos := rec.start
	remaining := int(rec.end - rec.start)
	chunkIndex := l.findChunk(pos)
	for remaining > 0 {
		c := &l.chunks[chunkIndex]
		off := int(pos - c.base)
		n := min(remaining, len(c.data)-off)
		dst = append(dst, c.data[off:off+n]...)
		pos += uint64(n)
		remaining -= n
		chunkIndex++
	}
	return dst
}

// LineTextBytes returns line i's UTF-8 text as a borrowed read-only slice.
// The slice is valid only until the next Log mutation and must not be modified.
// It returns nil for an empty or out-of-range line. Lines stored as
// replacements or split across chunk boundaries are returned as a copy.
func (l *Log) LineTextBytes(i int) []byte {
	rec, ok := l.line(i)
	if !ok {
		return nil
	}
	if rec.replacement != nil {
		return []byte(rec.replacement.text)
	}
	if rec.start == rec.end {
		return nil
	}
	size := int(rec.end - rec.start)
	chunkIndex := l.findChunk(rec.start)
	c := &l.chunks[chunkIndex]
	off := int(rec.start - c.base)
	if off+size <= len(c.data) {
		return c.data[off : off+size]
	}
	return []byte(l.LineText(i))
}

// LineMeta returns a copy of line i's metadata, or zero Meta when i is out of
// range.
func (l *Log) LineMeta(i int) Meta {
	rec, ok := l.line(i)
	if !ok {
		return Meta{}
	}
	return rec.meta
}

// LineSpans returns a borrowed, read-only view of line i's span runs. The
// view is valid only until the next Log mutation and must not be retained or
// modified. It returns nil for an out-of-range index or a line without spans.
func (l *Log) LineSpans(i int) []Span {
	rec, ok := l.line(i)
	if !ok {
		return nil
	}
	if rec.replacement != nil {
		return rec.replacement.spans
	}
	if rec.spanStart == rec.spanEnd {
		return nil
	}
	return l.spans[rec.spanStart:rec.spanEnd:rec.spanEnd]
}

// ReplaceLine replaces one line without changing its position. The original
// chunk storage remains available to front trimming, while the replacement
// owns its encoded text and spans. Validation failure leaves the line intact.
func (l *Log) ReplaceLine(i int, text string, meta Meta, spans []Span) error {
	if i < 0 || i >= l.count {
		return ErrInvalidLine
	}
	if !utf8.ValidString(text) {
		return ErrInvalidUTF8
	}
	if meta.Columns < 0 {
		return ErrInvalidColumns
	}
	if err := validateSpans(text, meta.Columns, spans); err != nil {
		return err
	}

	rec := l.linePtr(i)
	l.logicalSize += len(text) - rec.meta.LogicalBytes
	meta.LogicalBytes = len(text)
	rec.meta = meta
	if rec.replacement == nil {
		rec.replacement = new(lineReplacement)
	}
	rec.replacement.text = strings.Clone(text)
	rec.replacement.spans = slices.Clone(spans)
	return nil
}

// TrimBeforeLine drops the first i lines. Indices at or beyond Len drop all
// lines; non-positive indices are no-ops. Dropping all lines resets byte
// offsets while retaining reusable line, span, and one-chunk capacity.
func (l *Log) TrimBeforeLine(i int) {
	if i <= 0 || l.count == 0 {
		return
	}
	if i >= l.count {
		l.reset()
		return
	}

	first := l.linePtr(i)
	firstByte := first.start
	firstSpan := first.spanStart
	for range i {
		rec := l.linePtr(0)
		l.logicalSize -= rec.meta.LogicalBytes
		*rec = line{}
		l.head++
		if l.head == len(l.lines) {
			l.head = 0
		}
		l.count--
	}
	l.spanHead = firstSpan
	l.compactSpans()
	l.trimChunks(firstByte)
}

// TruncateLines drops lines at and after i, retaining the first i lines.
// Indices at or beyond Len are no-ops. Tail text, spans, and whole chunks are
// reclaimed immediately; one chunk remains available for reuse.
func (l *Log) TruncateLines(i int) {
	if i < 0 {
		i = 0
	}
	if i >= l.count {
		return
	}
	if i == 0 {
		l.reset()
		return
	}

	last := l.linePtr(i - 1)
	lastByte, lastSpan := last.end, last.spanEnd
	for j := i; j < l.count; j++ {
		rec := l.linePtr(j)
		l.logicalSize -= rec.meta.LogicalBytes
		*rec = line{}
	}
	l.count = i
	clear(l.spans[lastSpan:])
	l.spans = l.spans[:lastSpan]
	l.truncateChunks(lastByte)
}

// Len returns the number of retained lines.
func (l *Log) Len() int { return l.count }

// Bytes returns the number of retained logical UTF-8 bytes.
func (l *Log) Bytes() int { return l.logicalSize }

// Release drops all retained and reusable storage. It is idempotent, and the
// released Log may be reused as a zero-value Log.
func (l *Log) Release() {
	if l != nil {
		*l = Log{}
	}
}

func validateSpans[T ~string | ~[]byte](text T, columns int, spans []Span) error {
	if len(spans) == 0 {
		if columns < len(text) {
			return ErrInvalidSpan
		}
		for i := range len(text) {
			if text[i] >= utf8.RuneSelf {
				return ErrInvalidSpan
			}
		}
		return nil
	}

	bytePos := 0
	columnCount := uint64(0)
	for _, span := range spans {
		if span.Columns == 0 ||
			uint64(span.ByteOff) != uint64(bytePos) ||
			span.Flags&^spanFlagsMask != 0 ||
			span.Flags&(SpanWide|SpanCont) == SpanWide|SpanCont && span.Columns%2 != 0 ||
			span.Flags&SpanCombining != 0 && span.Columns != 1 {
			return ErrInvalidSpan
		}
		end := uint64(span.ByteOff) + uint64(span.ByteLen)
		if end > uint64(len(text)) {
			return ErrInvalidSpan
		}
		if span.ByteLen == 0 {
			switch {
			case span.Flags&SpanStyleOnlyBlank != 0:
				if span.Flags&(SpanWide|SpanCont|SpanCombining) != 0 {
					return ErrInvalidSpan
				}
			case span.Flags&SpanCont != 0:
				if span.Flags&(SpanWide|SpanCombining) != 0 {
					return ErrInvalidSpan
				}
			default:
				return ErrInvalidSpan
			}
		} else {
			if span.Flags&SpanStyleOnlyBlank != 0 ||
				end < uint64(len(text)) && !utf8.RuneStart(text[end]) {
				return ErrInvalidSpan
			}
		}
		bytePos = int(end)
		columnCount += uint64(span.Columns)
		if columnCount > uint64(columns) {
			return ErrInvalidSpan
		}
	}
	// Spans may stop before the row's right edge: uncovered trailing cells are
	// implicit default blank cells, not an error. Only an over-count is invalid.
	if bytePos != len(text) {
		return ErrInvalidSpan
	}
	return nil
}

func (l *Log) appendText(text string) {
	for len(text) > 0 {
		c := l.writeChunk()
		n := min(len(text), ChunkSize-len(c.data))
		c.data = append(c.data, text[:n]...)
		l.nextOffset += uint64(n)
		text = text[n:]
	}
}

func (l *Log) appendBytes(text []byte) {
	for len(text) > 0 {
		c := l.writeChunk()
		n := min(len(text), ChunkSize-len(c.data))
		c.data = append(c.data, text[:n]...)
		l.nextOffset += uint64(n)
		text = text[n:]
	}
}

func (l *Log) truncateChunks(offset uint64) {
	cut := len(l.chunks)
	for i := l.firstChunk; i < len(l.chunks); i++ {
		if l.chunks[i].base >= offset {
			cut = i
			break
		}
	}
	for i := cut; i < len(l.chunks); i++ {
		l.recycleChunk(&l.chunks[i])
	}
	l.chunks = l.chunks[:cut]
	if cut > l.firstChunk {
		c := &l.chunks[cut-1]
		if off := offset - c.base; off < uint64(len(c.data)) {
			c.data = c.data[:off]
		}
	}
	if l.firstChunk == len(l.chunks) {
		clear(l.chunks)
		l.chunks = l.chunks[:0]
		l.firstChunk = 0
	}
	l.nextOffset = offset
}

func (l *Log) writeChunk() *chunk {
	if l.firstChunk < len(l.chunks) {
		c := &l.chunks[len(l.chunks)-1]
		if len(c.data) < ChunkSize {
			return c
		}
	}

	if l.firstChunk == len(l.chunks) && len(l.chunks) > 0 {
		clear(l.chunks)
		l.chunks = l.chunks[:0]
		l.firstChunk = 0
	}
	data := l.spare
	if data == nil {
		data = make([]byte, 0, ChunkSize)
	} else {
		data = data[:0]
		l.spare = nil
	}
	l.chunks = append(l.chunks, chunk{base: l.nextOffset, data: data})
	return &l.chunks[len(l.chunks)-1]
}

func (l *Log) findChunk(offset uint64) int {
	active := len(l.chunks) - l.firstChunk
	i := sort.Search(active, func(i int) bool {
		c := l.chunks[l.firstChunk+i]
		return offset < c.base+uint64(len(c.data))
	})
	return l.firstChunk + i
}

func (l *Log) pushLine(rec line) {
	if l.count == len(l.lines) {
		grown := make([]line, max(16, 2*len(l.lines)))
		n := copy(grown, l.lines[l.head:])
		copy(grown[n:], l.lines[:l.head])
		l.lines = grown
		l.head = 0
	}
	index := l.head + l.count
	if index >= len(l.lines) {
		index -= len(l.lines)
	}
	l.lines[index] = rec
	l.count++
}

func (l *Log) line(i int) (line, bool) {
	if i < 0 || i >= l.count {
		return line{}, false
	}
	return *l.linePtr(i), true
}

func (l *Log) linePtr(i int) *line {
	index := l.head + i
	if index >= len(l.lines) {
		index -= len(l.lines)
	}
	return &l.lines[index]
}

func (l *Log) trimChunks(firstByte uint64) {
	for l.firstChunk < len(l.chunks) {
		c := &l.chunks[l.firstChunk]
		if c.base+uint64(len(c.data)) > firstByte {
			break
		}
		l.recycleChunk(c)
		l.firstChunk++
	}
	if l.firstChunk == len(l.chunks) {
		clear(l.chunks)
		l.chunks = l.chunks[:0]
		l.firstChunk = 0
		return
	}
	if l.firstChunk >= 64 && l.firstChunk*2 >= len(l.chunks) {
		n := copy(l.chunks, l.chunks[l.firstChunk:])
		clear(l.chunks[n:])
		l.chunks = l.chunks[:n]
		l.firstChunk = 0
	}
}

func (l *Log) recycleChunk(c *chunk) {
	if c.data != nil && l.spare == nil {
		l.spare = c.data[:0]
	}
	c.data = nil
}

func (l *Log) compactSpans() {
	head := l.spanHead
	if head == 0 {
		return
	}
	if head != len(l.spans) && (head < 64 || head*2 < len(l.spans)) {
		return
	}
	n := copy(l.spans, l.spans[head:])
	clear(l.spans[n:])
	l.spans = l.spans[:n]
	l.spanHead = 0
	for i := range l.count {
		rec := l.linePtr(i)
		rec.spanStart -= head
		rec.spanEnd -= head
	}
}

func (l *Log) reset() {
	for i := l.firstChunk; i < len(l.chunks); i++ {
		l.recycleChunk(&l.chunks[i])
	}
	clear(l.chunks)
	l.chunks = l.chunks[:0]
	l.firstChunk = 0
	clear(l.lines)
	l.head, l.count = 0, 0
	clear(l.spans)
	l.spans = l.spans[:0]
	l.spanHead = 0
	l.nextOffset = 0
	l.logicalSize = 0
}
