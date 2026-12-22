package render

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func benchTerminal() *govt.Terminal {
	term := govt.New(govt.Options{Cols: 120, Rows: 40, MaxScrollback: 2000})
	for y := 0; y < 40; y++ {
		term.WriteString("The quick brown fox jumps over the lazy dog. 0123456789\r\n")
	}
	return term
}

func BenchmarkCapture(b *testing.B) {
	term := benchTerminal()
	b.ReportAllocs()
	for b.Loop() {
		_ = Capture(term)
	}
}

func BenchmarkTrackerCapture(b *testing.B) {
	term := benchTerminal()
	var tr Tracker
	b.ReportAllocs()
	for b.Loop() {
		_ = tr.Capture(term)
	}
}

func BenchmarkTrackerCaptureChanged(b *testing.B) {
	term := benchTerminal()
	var tr Tracker
	b.ReportAllocs()
	for b.Loop() {
		_, _ = term.WriteString("\r")
		_ = tr.Capture(term)
	}
}

func BenchmarkFrameBufferCapture(b *testing.B) {
	term := benchTerminal()
	var fb FrameBuffer
	b.ReportAllocs()
	for b.Loop() {
		_ = fb.Capture(term)
	}
}

func BenchmarkBufferedTrackerCapture(b *testing.B) {
	term := benchTerminal()
	var tr BufferedTracker
	b.ReportAllocs()
	for b.Loop() {
		_ = tr.Capture(term)
	}
}

func BenchmarkBufferedTrackerCaptureChanged(b *testing.B) {
	term := benchTerminal()
	var tr BufferedTracker
	b.ReportAllocs()
	for b.Loop() {
		_, _ = term.WriteString("\r")
		_ = tr.Capture(term)
	}
}

func BenchmarkFrameAppendText(b *testing.B) {
	term := benchTerminal()
	f := Capture(term)
	buf := make([]byte, 0, 4096)
	b.ReportAllocs()
	for b.Loop() {
		buf = f.AppendText(buf[:0])
	}
}

func BenchmarkFrameRowText(b *testing.B) {
	term := benchTerminal()
	f := Capture(term)
	b.ReportAllocs()
	for b.Loop() {
		n := 0
		for _, r := range f.Rows {
			n += len(r.Text())
		}
		_ = n
	}
}
