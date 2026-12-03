// Package ascii provides fast printable-ASCII scanning for the parser.
package ascii

// Scan returns the number of leading printable ASCII bytes (0x20..0x7e).
func Scan(b []byte) int {
	if len(b) == 0 {
		return 0
	}
	return scan(b)
}
