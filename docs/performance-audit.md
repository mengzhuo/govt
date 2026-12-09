# Performance audit — 2026-12-07

Method: go-performance-skills workflow (baseline -> profile -> single change ->
retest -> risk). Machine: Intel Xeon Gold 6240, Windows amd64, Go 1.27.3.

Baseline was v0.5.3 (e8224c5). The worktree stayed green after every change;
go test ./..., go test -tags purego ./... and go vet ./... pass. -race is not
available in this checkout because no CGO toolchain is installed.

## Baseline

| Path | Result |
|---|---:|
| BenchmarkTerminalASCII | ~252 MB/s, 0 allocs/op |
| Colored output, SGR per line | ~66 MB/s |
| Erase-line workload | ~62 MB/s |
| 80k-row scrollback, no byte cap | ~29 MB/s |
| 80k-row scrollback, 1 MiB cap | ~71 MB/s |

Profiles showed the remaining cost in printASCII/blankRow/scrollUp and
Parser.next; the scrollback and SIMD work had already removed the earlier
O(rows) and memclr hot spots.

## Findings and fixes

| Area | Finding | Change |
|---|---|---|
| Terminal.WriteString | []byte(s) copied the input on every call | feed Parser.WriteString directly; zero-copy unsafe.Slice view |
| Session.SendString | string->[]byte plus a second defensive copy | one []byte(v) copy enqueued directly |
| Session.WriteString | extra string->[]byte conversion before synchronous parse | zero-copy view; Write consumes it before returning |
| Terminal.sgr | deferred rollback closure installed for every SGR | install defer only when the test allocator hook is set |
| Screen.lineFeed | deferred semantic-prompt update on every line | moved to the single function exit |
| search.rowText | s += string(r) per combining rune; no builder capacity | strings.Builder + Grow, write runes directly |
| render.Row.Text | builder without capacity hint | Grow(last+1) |
| selection | per-line builders without capacity hints | Grow based on the cell span / line length |
| root rowText | allocated []rune, then copied to string | direct strings.Builder |
| Cell | 56 B with a 24 B Combining slice | 40 B with an 8 B immutable *Grapheme, COW on append |
| internal/cellfill | AVX2 kernels hard-coded to 56-byte cells | 40-byte fill/ASCII-fill/zero kernels |
| benchmarks | legacy b.N loops | b.Loop (Go 1.24+) |
| Screen.scrollbackBytes | unused wrapper | removed |

A fast path for simple CSI ... m sequences was prototyped and measured; it did
not improve colored throughput, so it was reverted rather than kept as a
second parsing path.

## Retest

| Path | Baseline | After |
|---|---:|---:|
| BenchmarkTerminalASCII | ~252 MB/s | ~314 MB/s, 0 allocs/op |
| Colored output | ~66 MB/s | ~80 MB/s |
| Erase line | ~62 MB/s | ~77 MB/s |
| 80k scrollback, no cap | ~29 MB/s | ~85 MB/s (steady state) |
| 80k scrollback, 1 MiB cap | ~71 MB/s | ~75 MB/s |

TestTerminalWriteStringNoAlloc pins WriteString at 0 allocs/call.

## Struct layout pass (2026-12-09)

- Reordered exported/internal struct fields by size/alignment using
  `fieldalignment`, preserving field comments.
- `Cell` remains 40 bytes; pointer first reduces leading pointer data, and the
  amd64/arm64/word ASCII-fill kernels now write the rune at offset 24.
- Windows `startupInfoEx` was intentionally left unchanged because its layout
  is part of the Win32 ABI.

## Scrollback lifecycle (2026-12-08)

- `ClearHistory` retains the row-ring buffer and recycles row cells into the
  screen spare pool. A 100-row clear/refill loop is pinned at 0 allocs/op by
  `TestClearHistoryRefillAllocs`; the ring capacity is asserted unchanged by
  `TestClearHistoryKeepsRingCapacity`.
- `ReleaseScrollback` is the explicit release path; setting MaxRows or
  MaxBytes to zero also releases the ring and spare cells.
- `SetScrollbackMaxBytes` uses allocation-free `rowByteLen`; `rowRing`
  `Truncate`/`KeepLast` now call a drop hook so evicted cells return to the
  spare pool.
- `ESC[3J` uses the same capacity-preserving clear as `ClearHistory`.
- `HistoryRowLen`/`HistoryRowWrapped` avoid full row copies in selection
  metadata loops; reflow reuses its active-row slice and preallocates rows.
- `Callbacks.SynchronizedOutput` removes per-write mode polling, and
  `Terminal.ScrollbackBytes` exposes the current logical byte count.
- `ScrollClear` uses `Row.Blank` instead of scanning cells or allocating a
  string per row; `RowPrompt` no longer clones the whole row.
- Reflow preserves the ring's configured limit; a blank active screen no
  longer clears scrollback on resize.

## arm64 / riscv64

- arm64: NEON kernels for 40-byte cell fill, ASCII fill and zero fill. ASCII
  scan and RGBA fill already had NEON paths.
- riscv64: no vector ISA is assumed; cell fill/ASCII fill/zero use five 64-bit
  stores per cell. ASCII scan checks 32 bytes per iteration and RGBA fill writes
  eight pixels per iteration.
- Full-screen erase (CSI 0J/1J/2J) sets Blank directly when no protected cells
  can remain, avoiding a rowBlank scan.
- riscv64 passed the full amd64-equivalent test suite on a SpacemiT X100
  (8 cores, Go 1.27). Measured: ScanASCII 4.9 GB/s, ParserASCII 4.9 GB/s,
  TerminalASCII 129 MB/s, cell style fill 17.3 GB/s vs 11.6 scalar,
  color.Fill 10.8 GB/s vs 2.4 scalar.
- arm64 still has no hardware/qemu here, so only cross-compilation and test
  compilation are verified; no arm64 performance number is claimed.

## Risks / follow-ups

- unsafe.StringData views are only valid for the synchronous call. Both call
  sites consume the bytes before returning; do not store the slice.
- The Cell/Grapheme change is API-breaking: Cell.Combining is now a pointer and
  combining updates are copy-on-write. Apps that append to or index the old
  []rune must use NewGrapheme/CombiningLen/CombiningAt/CombiningRunes.
- A combining rune append allocates one Grapheme when the payload changes.
  Combining runes are rare, but a grapheme-heavy workload should be re-profiled
  before release.
