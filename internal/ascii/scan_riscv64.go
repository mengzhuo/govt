//go:build riscv64

package ascii

func scan(b []byte) int {
	return scanASCIIWords(b)
}
