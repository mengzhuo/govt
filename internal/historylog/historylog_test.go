package historylog

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/mengzhuo/govt/color"
)

func appendLine(t *testing.T, log *Log, text string, meta Meta, spans []Span) {
	t.Helper()
	if err := log.AppendLine(text, meta, spans); err != nil {
		t.Fatalf("AppendLine(%d bytes): %v", len(text), err)
	}
}

func requireLine(t *testing.T, log *Log, i int, want string, wantMeta Meta) {
	t.Helper()
	if got := log.LineText(i); got != want {
		t.Fatalf("LineText(%d) length/content mismatch: got %d bytes, want %d", i, len(got), len(want))
	}
	wantMeta.LogicalBytes = len(want)
	if got := log.LineMeta(i); got != wantMeta {
		t.Fatalf("LineMeta(%d) = %+v, want %+v", i, got, wantMeta)
	}
}

func (l *Log) activeChunks() int { return len(l.chunks) - l.firstChunk }

func TestEmptyShortAndLongLines(t *testing.T) {
	var log Log
	defer log.Release()

	emptyMeta := Meta{ID: 1, Gen: 10, Wrapped: true, Prompt: PromptStart}
	appendLine(t, &log, "", emptyMeta, nil)
	shortMeta := Meta{ID: 2, Gen: 20, Columns: len("short"), Prompt: PromptContinuation}
	appendLine(t, &log, "short", shortMeta, nil)
	long := strings.Repeat("abc123", 3*ChunkSize/6+17)
	longMeta := Meta{ID: 3, Gen: 30, Columns: len(long)}
	appendLine(t, &log, long, longMeta, nil)

	if got := log.Len(); got != 3 {
		t.Fatalf("Len = %d, want 3", got)
	}
	if got, want := log.Bytes(), len("short")+len(long); got != want {
		t.Fatalf("Bytes = %d, want %d", got, want)
	}
	requireLine(t, &log, 0, "", emptyMeta)
	requireLine(t, &log, 1, "short", shortMeta)
	requireLine(t, &log, 2, long, longMeta)
	if got := log.LineSpans(1); got != nil {
		t.Fatalf("plain ASCII spans = %v, want nil", got)
	}
	if got := log.LineText(-1); got != "" {
		t.Fatalf("LineText(-1) = %q", got)
	}
	if got := log.LineMeta(log.Len()); got != (Meta{}) {
		t.Fatalf("out-of-range LineMeta = %+v", got)
	}

	wantChunks := (log.Bytes() + ChunkSize - 1) / ChunkSize
	if got := log.activeChunks(); got != wantChunks {
		t.Fatalf("active chunks = %d, want %d", got, wantChunks)
	}
	for i := log.firstChunk; i < len(log.chunks); i++ {
		c := log.chunks[i]
		if cap(c.data) != ChunkSize || len(c.data) > ChunkSize {
			t.Fatalf("chunk %d len/cap = %d/%d", i, len(c.data), cap(c.data))
		}
		if i+1 < len(log.chunks) && len(c.data) != ChunkSize {
			t.Fatalf("non-final chunk %d has %d bytes", i, len(c.data))
		}
	}
}

func TestCJKAndCombiningSpans(t *testing.T) {
	var log Log
	defer log.Release()

	text := "A界🙂e\u0301"
	spans := []Span{
		{ByteOff: 0, ByteLen: 1, Columns: 1},
		{ByteOff: 1, ByteLen: 3, Columns: 2, Flags: SpanWide | SpanCont},
		{ByteOff: 4, ByteLen: 4, Columns: 2, Flags: SpanWide | SpanCont},
		{ByteOff: 8, ByteLen: 3, Columns: 1, Flags: SpanCombining},
	}
	meta := Meta{ID: 42, Gen: 7, Columns: 6, Wrapped: true}
	appendLine(t, &log, text, meta, spans)
	requireLine(t, &log, 0, text, meta)
	if got := log.LineSpans(0); !slices.Equal(got, spans) {
		t.Fatalf("LineSpans = %#v, want %#v", got, spans)
	}

	// A wide lead and its continuation may also be separate synthetic runs.
	split := []Span{
		{ByteLen: 3, Columns: 1, Flags: SpanWide},
		{ByteOff: 3, Columns: 1, Flags: SpanCont},
	}
	appendLine(t, &log, "界", Meta{Columns: 2}, split)
	requireLine(t, &log, 1, "界", Meta{Columns: 2})
	if got := log.LineSpans(1); !slices.Equal(got, split) {
		t.Fatalf("split wide spans = %#v, want %#v", got, split)
	}
}

func TestStylesAndStyleOnlyBlanks(t *testing.T) {
	var log Log
	defer log.Release()

	red := Style{FG: color.RGBColor(0xff, 0x20, 0x10), Attrs: 1}
	blank := Style{BG: color.PaletteColor(4)}
	spans := []Span{
		{Style: red, ByteLen: 3, Columns: 3},
		{Style: blank, ByteOff: 3, Columns: 2, Flags: SpanStyleOnlyBlank},
	}
	appendLine(t, &log, "red", Meta{Columns: 5}, spans)
	requireLine(t, &log, 0, "red", Meta{Columns: 5})
	if got := log.LineSpans(0); !slices.Equal(got, spans) {
		t.Fatalf("style spans = %#v, want %#v", got, spans)
	}

	appendLine(t, &log, "plain", Meta{Columns: 5}, nil)
	if got := log.LineSpans(1); got != nil {
		t.Fatalf("default-style ASCII allocated spans: %#v", got)
	}
}

func TestLineCrossesChunkInsideUTF8Rune(t *testing.T) {
	var log Log
	defer log.Release()

	prefix := strings.Repeat("p", ChunkSize-1)
	appendLine(t, &log, prefix, Meta{Columns: len(prefix)}, nil)
	text := "界🙂Z"
	spans := []Span{
		{ByteLen: 3, Columns: 2, Flags: SpanWide | SpanCont},
		{ByteOff: 3, ByteLen: 4, Columns: 2, Flags: SpanWide | SpanCont},
		{ByteOff: 7, ByteLen: 1, Columns: 1},
	}
	appendLine(t, &log, text, Meta{Columns: 5}, spans)

	rec := log.linePtr(1)
	if rec.start != ChunkSize-1 || rec.end <= ChunkSize {
		t.Fatalf("cross-chunk offsets = [%d,%d)", rec.start, rec.end)
	}
	if got := log.activeChunks(); got != 2 {
		t.Fatalf("active chunks = %d, want 2", got)
	}
	requireLine(t, &log, 1, text, Meta{Columns: 5})
}

func TestTrimBeforeLineReclaimsFront(t *testing.T) {
	var log Log
	defer log.Release()

	for i := range 4 {
		text := strings.Repeat(string(rune('a'+i)), ChunkSize)
		span := Span{
			Style:   Style{FG: color.PaletteColor(uint8(i + 1))},
			ByteLen: uint32(len(text)),
			Columns: uint32(len(text)),
		}
		appendLine(t, &log, text, Meta{ID: uint64(i + 1), Columns: len(text)}, []Span{span})
	}
	tailSpan := Span{Style: Style{Attrs: 1}, ByteLen: 4, Columns: 4}
	appendLine(t, &log, "tail", Meta{ID: 5, Columns: 4}, []Span{tailSpan})
	if got := log.activeChunks(); got != 5 {
		t.Fatalf("chunks before trim = %d, want 5", got)
	}

	log.TrimBeforeLine(-1)
	log.TrimBeforeLine(0)
	if got := log.Len(); got != 5 {
		t.Fatalf("no-op trim changed Len to %d", got)
	}
	log.TrimBeforeLine(2)
	if got := log.Len(); got != 3 {
		t.Fatalf("Len after trim = %d, want 3", got)
	}
	if got, want := log.Bytes(), 2*ChunkSize+4; got != want {
		t.Fatalf("Bytes after trim = %d, want %d", got, want)
	}
	if got := log.activeChunks(); got != 3 {
		t.Fatalf("chunks after trim = %d, want 3", got)
	}
	if got := log.LineMeta(0).ID; got != 3 {
		t.Fatalf("first retained ID = %d, want 3", got)
	}
	if got := log.LineText(2); got != "tail" {
		t.Fatalf("tail text = %q", got)
	}
	if got := log.LineSpans(2); !slices.Equal(got, []Span{tailSpan}) {
		t.Fatalf("tail spans after trim = %#v", got)
	}

	log.TrimBeforeLine(1)
	if got := log.LineMeta(0).ID; got != 4 {
		t.Fatalf("first ID after second trim = %d, want 4", got)
	}
	if got := log.activeChunks(); got != 2 {
		t.Fatalf("chunks after second trim = %d, want 2", got)
	}
	log.TrimBeforeLine(100)
	if log.Len() != 0 || log.Bytes() != 0 || log.activeChunks() != 0 {
		t.Fatalf("full trim left len/bytes/chunks = %d/%d/%d", log.Len(), log.Bytes(), log.activeChunks())
	}
	if len(log.spans) != 0 || log.nextOffset != 0 {
		t.Fatalf("full trim left spans/next offset = %d/%d", len(log.spans), log.nextOffset)
	}
}

func TestTrimKeepsEmptyLineAtChunkBoundary(t *testing.T) {
	var log Log
	defer log.Release()

	appendLine(t, &log, strings.Repeat("x", ChunkSize), Meta{Columns: ChunkSize}, nil)
	appendLine(t, &log, "", Meta{ID: 2}, nil)
	appendLine(t, &log, "kept", Meta{ID: 3, Columns: 4}, nil)
	log.TrimBeforeLine(1)
	if got := log.activeChunks(); got != 1 {
		t.Fatalf("chunks = %d, want 1", got)
	}
	requireLine(t, &log, 0, "", Meta{ID: 2})
	requireLine(t, &log, 1, "kept", Meta{ID: 3, Columns: 4})
}

func TestSpanScratchAndStorageReuse(t *testing.T) {
	var log Log
	defer log.Release()

	scratch := make([]Span, 0, 1)
	for i := range 70 {
		style := Style{FG: color.PaletteColor(uint8(i + 1))}
		scratch = append(scratch[:0], Span{Style: style, ByteLen: 1, Columns: 1})
		text := string(rune('a' + i%26))
		appendLine(t, &log, text, Meta{ID: uint64(i + 1), Columns: 1}, scratch)
		scratch[0].Style = Style{}
	}
	if got := log.LineSpans(0)[0].Style.FG; got != color.PaletteColor(1) {
		t.Fatalf("caller scratch mutation changed stored style to %v", got)
	}

	log.TrimBeforeLine(65)
	if log.spanHead != 0 || len(log.spans) != 5 {
		t.Fatalf("span arena was not compacted: head=%d len=%d", log.spanHead, len(log.spans))
	}
	for i := range log.Len() {
		want := color.PaletteColor(uint8(66 + i))
		if got := log.LineSpans(i)[0].Style.FG; got != want {
			t.Fatalf("retained line %d style = %v, want %v", i, got, want)
		}
	}

	spanCapacity := cap(log.spans)
	log.TrimBeforeLine(log.Len())
	if cap(log.spare) != ChunkSize {
		t.Fatalf("full trim did not retain a reusable chunk: cap=%d", cap(log.spare))
	}
	style := Style{FG: color.RGBColor(1, 2, 3)}
	scratch = append(scratch[:0], Span{Style: style, ByteLen: 3, Columns: 3})
	appendLine(t, &log, "new", Meta{ID: 99, Columns: 3}, scratch)
	if log.spare != nil {
		t.Fatal("append did not consume the reusable chunk")
	}
	if cap(log.spans) != spanCapacity {
		t.Fatalf("span capacity changed across reuse: got %d, want %d", cap(log.spans), spanCapacity)
	}
	requireLine(t, &log, 0, "new", Meta{ID: 99, Columns: 3})
	if got := log.LineSpans(0); !slices.Equal(got, scratch) {
		t.Fatalf("reused spans = %#v, want %#v", got, scratch)
	}
}

func TestRelease(t *testing.T) {
	log := New()
	text := strings.Repeat("r", 2*ChunkSize)
	span := Span{Style: Style{Attrs: 1}, ByteLen: uint32(len(text)), Columns: uint32(len(text))}
	appendLine(t, log, text, Meta{Columns: len(text)}, []Span{span})

	log.Release()
	if log.Len() != 0 || log.Bytes() != 0 || log.chunks != nil ||
		log.lines != nil || log.spans != nil || log.spare != nil || log.nextOffset != 0 {
		t.Fatalf("Release left storage behind: %+v", log)
	}
	log.Release()
	appendLine(t, log, "after", Meta{Columns: 5}, nil)
	requireLine(t, log, 0, "after", Meta{Columns: 5})
}

func TestAppendValidationIsAtomic(t *testing.T) {
	var log Log
	defer log.Release()

	tests := []struct {
		name    string
		text    string
		columns int
		spans   []Span
		want    error
	}{
		{name: "UTF-8", text: string([]byte{0xff}), want: ErrInvalidUTF8},
		{name: "columns", text: "x", columns: -1, want: ErrInvalidColumns},
		{name: "CJK without spans", text: "界", columns: 2, want: ErrInvalidSpan},
		{name: "missing bytes", text: "xy", columns: 1, spans: []Span{{ByteLen: 1, Columns: 1}}, want: ErrInvalidSpan},
		{name: "column mismatch", text: "xy", columns: 1, spans: []Span{{ByteLen: 2, Columns: 2}}, want: ErrInvalidSpan},
		{name: "gap", text: "xy", columns: 2, spans: []Span{{ByteOff: 1, ByteLen: 1, Columns: 2}}, want: ErrInvalidSpan},
		{name: "text on blank", text: " ", columns: 1, spans: []Span{{ByteLen: 1, Columns: 1, Flags: SpanStyleOnlyBlank}}, want: ErrInvalidSpan},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := log.AppendLine(test.text, Meta{Columns: test.columns}, test.spans)
			if !errors.Is(err, test.want) {
				t.Fatalf("AppendLine error = %v, want %v", err, test.want)
			}
			if log.Len() != 0 || log.Bytes() != 0 || log.nextOffset != 0 || len(log.spans) != 0 {
				t.Fatal("failed append mutated the log")
			}
		})
	}
}

func TestAppendLineTo(t *testing.T) {
	var log Log
	defer log.Release()
	appendLine(t, &log, "short", Meta{Columns: 5}, nil)
	long := strings.Repeat("abc123", 3*ChunkSize/6+17)
	appendLine(t, &log, long, Meta{Columns: len(long)}, nil)
	for _, i := range []int{0, 1} {
		dst := log.AppendLineTo([]byte("pre:"), i)
		if got, want := string(dst), "pre:"+log.LineText(i); got != want {
			t.Fatalf("AppendLineTo(%d) mismatch: got %d bytes, want %d", i, len(got), len(want))
		}
	}
	if got := string(log.AppendLineTo([]byte("keep"), -1)); got != "keep" {
		t.Fatalf("AppendLineTo(-1) = %q", got)
	}
}
