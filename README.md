# govt — pure-Go VT terminal core

[![CI](https://github.com/mengzhuo/govt/actions/workflows/ci.yml/badge.svg)](https://github.com/mengzhuo/govt/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/mengzhuo/govt.svg)](https://pkg.go.dev/github.com/mengzhuo/govt)
[![codecov](https://codecov.io/gh/mengzhuo/govt/graph/badge.svg)](https://app.codecov.io/gh/mengzhuo/govt)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**English** | [Chinese](README.zh-CN.md)

govt is an embeddable VT terminal emulator core for terminal libraries and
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
- Keyboard protocols: legacy xterm, xterm modifyOtherKeys, and the Kitty
  keyboard protocol with press/repeat/release events, alternate keys and text.
- Stable selections bound to Revision and logical RowID.
- Render frames include palette, default colors, cursor color and hyperlink URIs.
- Session transport queue, coalesced redraws, process exit codes and OnExit.
- Reusable color package: palettes, parsing, RGBA fill, and alpha blending.
- SIMD acceleration on amd64 and arm64, with pure-Go fallbacks. SVE is
  opt-in through Go's SIMD experiment; cell fill/erase uses AVX2 on amd64 and
  NEON on arm64.
- Fixed-capacity scrollback ring: row eviction is O(1) and allocation-free.
- Compact 40-byte cells with a fixed-size immutable `Grapheme` payload.
- Linux PTY support in pty/unix and Windows ConPTY in pty/windows.
- Other Unix platforms remain a backend boundary.
- Assembly stays in subpackages (internal/ascii, color, internal/cpu); the root
  package is pure Go.

## Concurrency

`Terminal` and its `Screen` values are safe for concurrent use. Mutating
methods take an exclusive lock and read accessors share a read lock. Use
`Terminal.WithReadView` (or `AcquireReadView` / `Release` in hot paths) for a
consistent multi-field read; `render.Capture` uses that path. Interface-based
helpers such as `search.FindTerminal` and the selection APIs can run against that
`ReadView` inside `WithReadView` to stay under one lock. `Session` continues to
serialize a full session and its redraws.

Callbacks, a `ResponseWriter`, and `WithHistoryRow` callbacks run synchronously
while the lock is held and must not call back into `Terminal` or `Screen`.
`HistoryRowRef` and `Screen.Row` return borrowed storage that is not guarded
after the call returns; serialize those with writers or use `HistoryRow` /
`WithHistoryRow`.

## Install

~~~sh
go get github.com/mengzhuo/govt@latest
~~~

Go 1.27 or newer is required.

## Quick start

~~~go
package main

import (
	"fmt"

	"github.com/mengzhuo/govt"
)

func main() {
	term := govt.New(govt.Options{Cols: 80, Rows: 24, MaxScrollback: 2000})
	_, _ = term.WriteString("hello \x1b[1;31mworld\x1b[0m\r\n")
	fmt.Println(term.Screen().Line(0))
}
~~~

See the [API documentation](https://pkg.go.dev/github.com/mengzhuo/govt) and
[examples](example_test.go) for more.

## Packages

| Package | Purpose |
| --- | --- |
| github.com/mengzhuo/govt | Parser, terminal state, screen model, styles and modes |
| github.com/mengzhuo/govt/mode | Read-only mode state shared by the core and input encoders |
| github.com/mengzhuo/govt/input | xterm, modifyOtherKeys and Kitty keyboard encoding plus mouse/paste/focus |
| github.com/mengzhuo/govt/keybind | Keybinding trigger/action parser, sequences and chains |
| github.com/mengzhuo/govt/selection | Revision/RowID-bound cell, word and line selection |
| github.com/mengzhuo/govt/render | Themed immutable frames, dirty tracking and hyperlink tables |
| github.com/mengzhuo/govt/search | Text search over frames and terminal history |
| github.com/mengzhuo/govt/session | Locking, coalesced redraw, send queue, OnExit and process exit |
| github.com/mengzhuo/govt/pty | Transport interface with resize and process wait |
| github.com/mengzhuo/govt/pty/unix | Linux PTY implementation |
| github.com/mengzhuo/govt/pty/windows | Windows ConPTY implementation |
| github.com/mengzhuo/govt/testkit | Reusable byte fixtures and test assertions |
| github.com/mengzhuo/govt/color | Palette, color parsing, RGBA and blending helpers |
| github.com/mengzhuo/govt/cmd/govtplay | Demo: render captured terminal output as text, ANSI or HTML |

## Core APIs

Integrations can read history, detect stale snapshots and manage the viewport
without touching private fields:

~~~go
term.HistoryLen()
term.HistoryCell(row, col)
term.HistoryRow(row)
term.Revision()
term.RowID(row)
term.SetDefaultCursor(govt.CursorBar, false)

term.ScrollBy(3)
term.ScrollToRow(0)
term.ScrollToBottom()
term.AtBottom()
~~~

`RowID` identifies a logical line and survives scrolling and reflow;
wrapped rows share the same ID.

### Input, selection, frames and session

~~~go
// Keyboard protocols.
term.KittyKeyboard()
term.ModifyOtherKeys()
key := input.KeyEvent{Rune: '2', ShiftedRune: '@', Mods: input.ModShift, Action: input.KeyPress}

// Stable selection.
sel := selection.NewAt(term, selection.Point{Row: 4, Col: 2})
sel.ExtendAt(term, selection.Point{Row: 6, Col: 8})
sel.Stale(term) // true after new output; Text still resolves by RowID
sel.Text(term)

// Frame metadata.
f := render.Capture(term)
f.Palette[f.Rows[0].Cells[0].Style.FG.PaletteIndex()]
f.DefaultFG
f.DefaultBG
f.CursorColor
f.Hyperlinks[f.Rows[0].Cells[0].Link]

// Session lifecycle.
s := session.New(term)
s.Attach(transport)
s.SendString("echo hello\r")
s.OnExit(func(e session.Exit) { /* e.Code */ })
s.Resize(120, 40)
exit := s.Wait()
s.Close()
~~~

Printable key events can provide `ShiftedRune` or `Text`; when only the
physical key is available, a US-layout shift fallback is used.

`session` does not import a PTY backend; `pty.Transport` now includes
`Wait() (int, error)`, and `pty/windows.Close` gives ConPTY a short graceful
shutdown window before terminating the child.

`pty` defines the transport boundary. `pty/unix` implements Linux PTYs and
`pty/windows` implements ConPTY; other Unix targets return `pty.ErrUnsupported`
until a host implements them.

## Package boundaries

The root package owns parser and terminal state only. `mode` is a small
shared state package. `input` depends only on `mode`; `selection`, `render`,
`search` and `session` depend on govt; `search` also builds on `render`.
`pty` has no dependency on the govt core, and `session` has no pty dependency. Host applications
assemble these packages themselves.

## Platform support

| Architecture | Implementation |
| --- | --- |
| amd64 | AVX2 (ASCII, RGBA, 40-byte cell fill), then SSE2, then pure Go |
| arm64 | NEON (ASCII, RGBA, 40-byte cell fill); SVE with GOEXPERIMENT=simd |
| riscv64 | 8-byte SWAR ASCII scan, word-at-a-time RGBA and cell fill |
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
| Parser ASCII | about 34 GB/s (AVX2) |
| color.Fill | about 63 GB/s (AVX2) |
| Cell style fill | about 35.7 GB/s (AVX2), scalar about 17.9 GB/s |
| Terminal text (120x40) | about 500 MB/s |
| Colored output (SGR per line) | about 80 MB/s |
| Erase-line workload | about 77 MB/s |
| 80k-row scrollback, no byte cap | about 85 MB/s |
| 80k-row scrollback, 1 MiB cap | about 75 MB/s |
| color.BlendOver | about 17.5 GB/s (AVX2) |

See [docs/performance-audit.md](docs/performance-audit.md) for the latest
baseline, profile evidence, changes and risks.

riscv64 (SpacemiT X100, Go 1.27, 8 cores):

| Path | Throughput |
| --- | --- |
| ASCII scan (32B SWAR) | about 4.9 GB/s |
| Parser ASCII | about 4.9 GB/s |
| Terminal text (120x40) | about 129 MB/s |
| Cell style fill (word path) | about 17.3 GB/s (scalar about 11.6) |
| color.Fill (word path) | about 10.8 GB/s (scalar about 2.4) |

Ghostty parity tests live in the black-box `tests/` package and exercise only
the public API.

Run the benchmarks locally:

~~~sh
go test -bench . ./...
go test -tags purego -bench . ./...
~~~

## Testing

The project uses table tests, SIMD-versus-scalar comparisons, examples, a fuzz
target, and a linux/windows/macos CI matrix. Ghostty parity tests are black-box
in tests/; internal unit tests remain next to the code:

~~~sh
go test ./...
go test -tags purego ./...
go vet ./...
go test -run '^$' -fuzz=FuzzTerminal -fuzztime=30s
~~~

CI uploads statement coverage on every run with -coverpkg=./..., so the
black-box parity suite is attributed to the packages it exercises; see
Codecov for the current figure. Windows CI also runs ConPTY
round-trip and resize tests when ConPTY is available. See
[.github/workflows/ci.yml](.github/workflows/ci.yml).

## Contributing

Issues and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md)
for development and benchmark guidance, [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)
for community expectations, and [SECURITY.md](SECURITY.md) for private reports.

## License

MIT. See [LICENSE](LICENSE).
