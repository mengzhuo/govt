package ascii

import "testing"

func TestScanEdges(t *testing.T) {
	if got := Scan(nil); got != 0 {
		t.Fatalf("nil = %d", got)
	}
	if got := Scan([]byte("abc")); got != 3 {
		t.Fatalf("plain = %d", got)
	}
	if got := Scan([]byte("ab\x1bcd")); got != 2 {
		t.Fatalf("control = %d", got)
	}
	if got := Scan([]byte("abcdefgh")); got != 8 {
		t.Fatalf("word = %d", got)
	}
	if got := scanASCIIWords([]byte("abcdefgh\x1b")); got != 8 {
		t.Fatalf("words = %d", got)
	}
	if !asciiWordAllPrintable(0x2020202020202020) {
		t.Fatal("all printable")
	}
}
