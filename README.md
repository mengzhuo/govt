# vt — pure-Go VT terminal core

[![CI](https://github.com/mengzhuo/vt/actions/workflows/ci.yml/badge.svg)](https://github.com/mengzhuo/vt/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/mengzhuo/vt.svg)](https://pkg.go.dev/github.com/mengzhuo/vt)
[![codecov](https://codecov.io/gh/mengzhuo/vt/graph/badge.svg)](https://app.codecov.io/gh/mengzhuo/vt)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**English** | [Chinese](README.zh-CN.md)

vt is an embeddable VT terminal emulator core for terminal libraries and
renderers. It parses PTY output, maintains screen, scrollback, cursor, style,
and mode state, and exposes the result as a Cell grid.

It is an independent implementation of the DEC/xterm behavior model. It does
not contain or link Ghostty (Zig) code.

## Features

- Pure Go: standard library only, no cgo, no third-party dependencies.
- Layered design: Parser, Terminal, and Screen can be embedded together or
  used separately.
- Screen model: primary/alternate screens, scrollback, DECSTBM margins,
  reflow on resize, wide cells, grapheme clusters, insert/delete/erase,
  tabs, autowrap, and origin mode.
- Protocol coverage: CSI, OSC, DCS, SOS, PM, APC, C0/C1, UTF-8, SGR,
  mouse modes, bracketed paste, hyperlinks, clipboard, and terminal queries.
- Reusable color package: palettes, parsing, RGBA fill, and alpha blending.
- SIMD acceleration on amd64 and arm64, with pure-Go fallbacks. SVE is
  opt-in through Go's SIMD experiment.
- Assembly stays in subpackages (internal/ascii, color, internal/cpu); the root
  package is pure Go.

## Install

~~~sh
go get github.com/mengzhuo/vt@latest
~~~

Go 1.27 or newer is required.

## Quick start

~~~go
package main

import (
	"fmt"

	"github.com/mengzhuo/vt"
)

func main() {
	term := vt.New(vt.Options{Cols: 80, Rows: 24, MaxScrollback: 2000})
	_, _ = term.WriteString("hello \x1b[1;31mworld\x1b[0m\r\n")
	fmt.Println(term.Screen().Line(0))
}
~~~

See the [API documentation](https://pkg.go.dev/github.com/mengzhuo/vt) and
[examples](example_test.go) for more.

## Packages

| Package | Purpose |
| --- | --- |
| github.com/mengzhuo/vt | Parser, terminal state, screen model, styles and modes |
| github.com/mengzhuo/vt/color | Palette, color parsing, RGBA and blending helpers |
| github.com/mengzhuo/vt/cmd/vtplay | Demo: render captured terminal output as text, ANSI or HTML |

## Platform support

| Architecture | Implementation |
| --- | --- |
| amd64 | AVX2, then SSE2, then pure Go |
| arm64 | NEON by default; SVE with GOEXPERIMENT=simd, then NEON |
| riscv64 | 8-byte SWAR ASCII scan and word-at-a-time fill |
| other | pure Go |

Build tags:

~~~sh
go test ./...                          # default
go test -tags purego ./...             # force pure-Go kernels
GOEXPERIMENT=simd go test ./...        # arm64 SVE
~~~

## Performance

Representative amd64 results on a Xeon Gold 6240:

| Path | Throughput |
| --- | --- |
| ASCII scan | about 36 GB/s (AVX2) |
| Parser ASCII | about 31 GB/s (AVX2) |
| color.Fill | about 63 GB/s (AVX2) |
| color.BlendOver | about 17.5 GB/s (AVX2) |

Run the benchmarks locally:

~~~sh
go test -bench . ./...
go test -tags purego -bench . ./...
~~~

## Testing

The project uses table tests, SIMD-versus-scalar comparisons, examples, a fuzz
target, and a linux/windows/macos CI matrix:

~~~sh
go test ./...
go test -tags purego ./...
go vet ./...
go test -run '^$' -fuzz=FuzzTerminal -fuzztime=30s
~~~

Current coverage is about 90% of statements. See
[.github/workflows/ci.yml](.github/workflows/ci.yml).

## Contributing

Issues and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md)
for development and benchmark guidance, [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)
for community expectations, and [SECURITY.md](SECURITY.md) for private reports.

## License

MIT. See [LICENSE](LICENSE).
