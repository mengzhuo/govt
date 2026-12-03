package input

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

type chunkWriter struct {
	buf    bytes.Buffer
	writes int
	limit  int
}

func (w *chunkWriter) Write(p []byte) (int, error) {
	if w.limit > 0 && w.buf.Len()+len(p) > w.limit {
		return 0, errors.New("buffer too small")
	}
	w.writes++
	return w.buf.Write(p)
}

func TestGhosttyPasteWriterBracketed(t *testing.T) {
	var w bytes.Buffer
	if err := EncodePasteTo(&w, "hel\x1blo\nworld", true); err != nil {
		t.Fatal(err)
	}
	if got := w.String(); got != "\x1b[200~hel lo\nworld\x1b[201~" {
		t.Fatalf("bracketed = %q", got)
	}
}

func TestGhosttyPasteWriterUnbracketed(t *testing.T) {
	var w bytes.Buffer
	if err := EncodePasteTo(&w, "hel\x00lo\r\nworld", false); err != nil {
		t.Fatal(err)
	}
	if got := w.String(); got != "hel lo\r\rworld" {
		t.Fatalf("unbracketed = %q", got)
	}
}

func TestGhosttyPasteWriterEmpty(t *testing.T) {
	var w bytes.Buffer
	if err := EncodePasteTo(&w, "", true); err != nil {
		t.Fatal(err)
	}
	if got := w.String(); got != "\x1b[200~\x1b[201~" {
		t.Fatalf("empty = %q", got)
	}
	w.Reset()
	if err := EncodePasteTo(&w, "", false); err != nil {
		t.Fatal(err)
	}
	if w.Len() != 0 {
		t.Fatalf("empty unbracketed = %q", w.String())
	}
}

func TestGhosttyPasteWriterChunks(t *testing.T) {
	w := &chunkWriter{}
	data := "line one\nline\x1btwo\nline three\n"
	if err := EncodePasteTo(w, data, true); err != nil {
		t.Fatal(err)
	}
	if w.writes < 2 {
		t.Fatalf("writes = %d", w.writes)
	}
	if got := w.buf.String(); got != "\x1b[200~line one\nline two\nline three\n\x1b[201~" {
		t.Fatalf("chunks = %q", got)
	}
	if strings.Count(w.buf.String(), "\x1b[200~") != 1 {
		t.Fatal("prefix missing")
	}
}

func TestGhosttyPasteWriterTooSmall(t *testing.T) {
	w := &chunkWriter{limit: 4}
	if err := EncodePasteTo(w, "hello", true); err == nil {
		t.Fatal("expected error")
	}
}
