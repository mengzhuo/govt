package govt

import (
	"bytes"
	"strings"
	"testing"
)

func TestScanASCII(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"abc", 3},
		{"abc", 3},
		{"abc", 0},
		{"abc", 3},
		{"你abc", 0},
		{"a b	c", 3},
		{" ~", 2},
	}
	for _, tc := range cases {
		b := []byte(tc.in)
		got := 0
		if len(b) > 0 {
			got = scanASCII(&b[0], len(b))
		}
		if got != tc.want {
			t.Fatalf("scanASCII(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}

	for n := 0; n < 80; n++ {
		b := bytes.Repeat([]byte("a"), n)
		want := n
		if n%7 == 0 && n > 0 {
			b[n-1] = 0x1b
			want = n - 1
		}
		got := 0
		if n > 0 {
			got = scanASCII(&b[0], n)
		}
		if got != want {
			t.Fatalf("len %d = %d, want %d", n, got, want)
		}
	}

	all := make([]byte, 65536)
	for i := range all {
		all[i] = byte('a' + i%26)
	}
	if got := scanASCII(&all[0], len(all)); got != len(all) {
		t.Fatalf("long scan = %d", got)
	}
	all[12345] = 0x1b
	if got := scanASCII(&all[0], len(all)); got != 12345 {
		t.Fatalf("long stop = %d", got)
	}
}

type asciiRecorder struct {
	BaseHandler
	runs  [][]byte
	runes []rune
}

func (h *asciiRecorder) PrintASCII(b []byte) {
	h.runs = append(h.runs, append([]byte(nil), b...))
	for _, c := range b {
		h.runes = append(h.runes, rune(c))
	}
}

func (h *asciiRecorder) Print(r rune) { h.runes = append(h.runes, r) }

func TestParserASCIIBatching(t *testing.T) {
	h := &asciiRecorder{}
	p := NewParser(h)
	p.WriteString("hello[31mred[0m你ok")
	if len(h.runs) != 3 {
		t.Fatalf("runs = %q", h.runs)
	}
	if string(h.runs[0]) != "hello" || string(h.runs[1]) != "red" || string(h.runs[2]) != "ok" {
		t.Fatalf("runs = %q", h.runs)
	}
	if got := string(h.runes); got != "hellored你ok" {
		t.Fatalf("runes = %q", got)
	}
}

func TestParserASCIIBatchingSplitWrites(t *testing.T) {
	h := &asciiRecorder{}
	p := NewParser(h)
	p.WriteString("ab")
	p.WriteString("cd")
	if len(h.runs) != 2 || string(h.runs[0]) != "ab" || string(h.runs[1]) != "cd" {
		t.Fatalf("runs = %q", h.runs)
	}
}

func TestTerminalASCIIFastPath(t *testing.T) {
	term := newTest(5, 2)
	feedTerm(term, "abcdefghij")
	wantLine(t, term, 0, "abcde")
	wantLine(t, term, 1, "fghij")
	c := term.Cursor()
	if !c.PendingWrap || c.X != 4 || c.Y != 1 {
		t.Fatalf("cursor = %+v", c)
	}
}

func TestTerminalASCIIFallbacks(t *testing.T) {
	term := newTest(10, 3)
	feedTerm(term, "[4habc")
	wantLine(t, term, 0, "abc")

	term = newTest(10, 3)
	feedTerm(term, "(0q")
	if r := term.Cell(0, 0).Rune; r != '\u23bc' {
		t.Fatalf("charset fallback = %q", r)
	}

	term = newTest(10, 3)
	feedTerm(term, "👨\u200dx")
	if got := term.Cell(0, 0).Text(); got != "👨\u200dx" {
		t.Fatalf("zwj fallback = %q", got)
	}

	term = newTest(6, 2)
	feedTerm(term, "你\x1b[1;2Hx")
	if term.Cell(0, 0).Rune != 0 || term.Cell(1, 0).Rune != 'x' {
		t.Fatalf("wide overwrite = %q %q", term.Cell(0, 0).Rune, term.Cell(1, 0).Rune)
	}

	term = newTest(3, 1)
	feedTerm(term, "[?7labcdef")
	wantLine(t, term, 0, "abf")
}

func BenchmarkScanASCII(b *testing.B) {
	data := bytes.Repeat([]byte("abcdefghijklmnopqrstuvwxyz0123456789"), 4096)
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scanASCII(&data[0], len(data))
	}
}

func BenchmarkTerminalASCII(b *testing.B) {
	data := bytes.Repeat([]byte("The quick brown fox jumps over the lazy dog. "), 2048)
	term := New(Options{Cols: 120, Rows: 40, MaxScrollback: 64})
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		term.Write(data)
	}
}

func TestParserASCIINonHandlerFallback(t *testing.T) {
	h := &record{} // record does not implement PrintASCII
	p := NewParser(h)
	p.WriteString(strings.Repeat("a", 40))
	if len(h.prints) != 40 {
		t.Fatalf("prints = %d", len(h.prints))
	}
}

type discardASCII struct {
	BaseHandler
	n int
}

func (h *discardASCII) PrintASCII(b []byte) { h.n += len(b) }
func (h *discardASCII) Print(rune)          {}

func BenchmarkParserASCII(b *testing.B) {
	data := bytes.Repeat([]byte("The quick brown fox jumps over the lazy dog. "), 2048)
	h := &discardASCII{}
	p := NewParser(h)
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.Write(data)
	}
}
