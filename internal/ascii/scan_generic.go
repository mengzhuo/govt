//go:build (!amd64 && !riscv64 && !arm64) || ((amd64 || arm64) && purego)

package ascii

func scan(b []byte) int {
	i := 0
	for i < len(b) && b[i] >= 0x20 && b[i] <= 0x7e {
		i++
	}
	return i
}
