package input

import "testing"

// Ghostty: "encodeWriter bracketed"
func TestGhosttyPasteBracketed(t *testing.T) {
	if got := string(EncodePaste("hel\x1blo\nworld", true)); got != "\x1b[200~hel lo\nworld\x1b[201~" {
		t.Fatalf("bracketed = %q", got)
	}
}

// Ghostty: "encodeWriter unbracketed"
func TestGhosttyPasteUnbracketed(t *testing.T) {
	if got := string(EncodePaste("hel\x00lo\r\nworld", false)); got != "hel lo\r\rworld" {
		t.Fatalf("unbracketed = %q", got)
	}
}

// Ghostty: "encodeWriter empty"
func TestGhosttyPasteEmpty(t *testing.T) {
	if got := string(EncodePaste("", true)); got != "\x1b[200~\x1b[201~" {
		t.Fatalf("empty bracketed = %q", got)
	}
	if got := string(EncodePaste("", false)); got != "" {
		t.Fatalf("empty = %q", got)
	}
}

// Ghostty: "encode unbracketed newlines"
func TestGhosttyPasteUnbracketedNewline(t *testing.T) {
	if got := string(EncodePaste("hello\nworld", false)); got != "hello\rworld" {
		t.Fatalf("newline = %q", got)
	}
}

// Ghostty: "encode unbracketed windows-stye newline"
func TestGhosttyPasteWindowsNewline(t *testing.T) {
	if got := string(EncodePaste("hello\r\nworld", false)); got != "hello\r\rworld" {
		t.Fatalf("windows newline = %q", got)
	}
}

// Ghostty: "encode strip unsafe bytes mutable bracketed"
func TestGhosttyPasteStripUnsafe(t *testing.T) {
	if got := string(EncodePaste("hel\x1blo\x00world", true)); got != "\x1b[200~hel lo world\x1b[201~" {
		t.Fatalf("strip = %q", got)
	}
}

// Ghostty: "encode strip multiple unsafe bytes"
func TestGhosttyPasteStripMultiple(t *testing.T) {
	if got := string(EncodePaste("\x00\x08\x7f", true)); got != "\x1b[200~   \x1b[201~" {
		t.Fatalf("strip multiple = %q", got)
	}
}
