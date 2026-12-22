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

## Render/search/selection fast paths (2026-12-14)

Method: same Xeon Gold 6240 Windows amd64 machine, Go 1.27.4. Before numbers
were taken first, then each path was changed and re-measured with
`go test -run '^$' -bench . -benchmem -benchtime=200ms`; treat the figures as
relative guidance rather than exact timings.

| Benchmark | Before | After |
|---|---:|---:|
| `render.Capture` (120x40) | 83.2 us, 43 allocs | 58.8 us, 3 allocs |
| `render.Tracker.Capture` (unchanged) | 80.7 us, 45 allocs | 58.8 us, 4 allocs |
| `selection.Text` blank tail | 35.8 us, 97 KiB, 30 allocs | 4.5 us, 5 B, 1 alloc |
| `selection.Text` 100-row range | 223 us, 394 KiB, 215 allocs | 41.4 us, 14 KiB, 3 allocs |
| `selection.Adjust` | 10.3 us, 6 allocs | 4.2 us, 0 allocs |
| `search.FindTerminal` miss, 500 rows | 2.14 ms, 3.59 MiB, 2505 allocs | 0.28 ms, 320 B, 7 allocs |
| `search.FindTerminal` hit, 500 rows | 2.18 ms, 3.64 MiB, 3015 allocs | 0.54 ms, 33 KiB, 17 allocs |
| `search.FindFrame` miss | 95 us, 160 allocs | 21.7 us, 7 allocs |
| `search.FindFrame` hit | 103.7 us, 206 allocs | 43.6 us, 14 allocs |
| `session.WriteString` with subscriber | 81.9 us, 43 allocs | 62.4 us, 3 allocs |
| `session.Snapshot` | 75.1 us, 43 allocs | 55.9 us, 3 allocs |
| `render.FrameBuffer.Capture` (reused storage) | n/a | 6.3 us, 0 allocs |
| `input` `EncodeTo` with a reused buffer | n/a | 0 allocs |

Changes:

- `render.Capture` uses the optional `HistoryRowRef` view and copies each
  row into one flat cell backing array; `Tracker.Capture` captures without a
  dirty slice and lets `Diff` allocate it once.
- `search` builds searchable text directly in folded or original form and
  maps match offsets to columns by re-walking the row cells only for matches,
  removing the per-row column slice. A per-call `rowSearcher` reuses one text
  buffer across rows, so a history search no longer allocates per row, and
  matches are appended directly into the caller's result slice.
  `FindTerminal` uses `HistoryRowRef` for built-in terminals.
- `selection` reads rows through `rowCells` (which uses `HistoryRowRef` when
  available) instead of copying every row. Blank-tail scans and Adjust no
  longer allocate row copies, and `TextTrim`/`rectangleText` build their
  result in a single output buffer with a reusable line scratch buffer.
- `Session.dispatch` reuses its callback slice on the dispatcher goroutine.
- The terminal hyperlink table sweeps links not referenced by either screen
  or scrollback every 1024 new links; empty tables return nil from
  `Hyperlinks`.
- `Terminal.Hyperlinks` now caches one immutable snapshot map and returns it
  to every capture until links change; `render.Capture` no longer builds a
  fresh hyperlink map per frame.
- `render.FrameBuffer` reuses row, cell and dirty storage for synchronous
  render loops; previous frames from the same buffer are invalidated by the
  next capture.
- `input` key and mouse sequence encoders build CSI sequences with
  `append`/`strconv.AppendInt` instead of `fmt.Sprintf`; new benchmarks show
  F5 and SGR mouse press at 1 alloc/op and arrow/repeat paths at 0-1 alloc/op.
  The new `EncodeTo`/`EncodeWithTo`/`KittySequence.EncodeTo` APIs append into
  a caller buffer and reach 0 allocs/op; `Encode` remains the one-slice
  convenience path.

## Post-0.8.0 follow-ups (2026-12-18)

- `Terminal.Hyperlinks` switched from a per-call map copy to a shared
  copy-on-write snapshot published by `publishLink`; a 60-link history
  capture (`BenchmarkTrackerCaptureLinks`, Xeon Gold 6240, Go 1.27.4)
  measures 64.5 us / 4 allocs, matching a link-free frame — the per-frame
  map rebuild is gone. Writers must treat the map as immutable.
- OSC 8 now keys `linkKeys` by id+URI: re-using an id with a different URI
  allocates a new cell link instead of aliasing the old URI.
- CI coverage uses `-coverpkg=./...`; local `go test -coverprofile ./...`
  attributes only same-package tests, which is why the root package reads
  73.7% while the real figure is higher once tests/ parity cases count.

Risks: `HistoryRowRef` slices are only valid until the next terminal mutation
and must not be modified. The hyperlink sweep is amortized but scans all live
cells on the interval. `Terminal.Hyperlinks` returns a shared immutable map;
mutating it corrupts later frames. Frames from a `FrameBuffer` alias its
storage and must not outlive the next capture.

Open opportunities:

- One-off `render.Capture` still copies every visible cell by design;
  high-frame-rate hosts should use `FrameBuffer`.
- CI now runs a benchmark smoke job and uploads its output as an artifact,
  but automatic regression thresholds against a stored baseline are still
  manual. staticcheck/govulncheck are not wired into CI yet.
- arm64/riscv64 benchmark numbers were not re-measured in this pass.
- `scripts/cyclo-allow.txt` is now empty: every production function is at or
  below the complexity threshold.

## Renderer-facing API pass (2026-12-18)

Consumer-audit follow-ups on the same machine:

| Benchmark | Before | After |
|---|---:|---:|
| `Tracker.Capture` (retained-safe frames) | 62.6 us, 4 allocs | unchanged by design |
| new `BufferedTracker.Capture` after warm-up | n/a | 6.6 us, 0 allocs |
| frame text of 120x40 via `Frame.AppendText` | 22.2 us, 39 allocs (per-row `Text()`) | 14.6 us, 0 allocs |
| `DiffInto` with caller scratch | 1 alloc/call | 0 allocs when capacity suffices |

- `BufferedTracker` alternates two FrameBuffers and stores the previous frame
  by value: capture N's frame is invalidated by capture N+2, so it fits
  immediate-consume render loops; plain `Tracker` keeps returning retained-
  safe frames and is unchanged.
- `Terminal/Screen.WithHistoryRow(row, fn)` bounds the HistoryRowRef aliasing
  borrow by callback scope; `HistoryRowText(row)` reads one row's text without
  copying cells.
- Row text stays computed on demand: `Row.Gen` already lets `sameRow` skip
  work, and caching strings per row would add invalidation and GC pressure
  for a win that `AppendText` captures without the complexity.

Risks: `BufferedTracker` frames must not outlive two more captures; `DiffInto`
hands the returned frame ownership of the caller's scratch slice.

## Plain ASCII scroll fast path (2026-12-22)

Method: go-performance-skills workflow on the same Xeon Gold 6240, Windows
amd64, Go 1.27.4, 120x40 terminal, Go benchmark default GOMAXPROCS (36).
Baseline was the worktree before this pass (including the renderer-facing
API changes above). `go test ./...` and `go test -tags purego ./...` were
green before and after; `-race` is unavailable because CGO is disabled.

Baseline, 10 samples (`go test . -run '^$' -bench '^BenchmarkTerminalASCII$'
-benchmem -benchtime=3s -count 10`):

| Metric | Before | After | Change |
|---|---:|---:|---:|
| `BenchmarkTerminalASCII-36` | 273.6 us/op | 180.9 us/op | -33.87% (p=0.000) |
| Throughput | 321.3 MiB/s | 485.8 MiB/s | +51.22% (p=0.000) |
| allocs/op | 0 | 0 | unchanged |

After is 20 samples on the final tree; benchstat input was n=10+20.
Command for the after run: same as baseline with `-count 20`. Raw benchmark
inputs and profiles are in the ignored `probe/perf/` scratch directory.

Profile evidence before this pass: `fillASCIIAVX2` 11.44 s (32.25%),
`zeroCellsAVX2` 10.35 s (29.18%), `runtime.memmove` 2.02 s (5.69%),
`Screen.nextGen` 2.00 s (5.64%), each out of 35.47 s CPU samples. The hot
loop was auto-wrapping across full rows, so every row paid the scroll blank
zero plus a full-template ASCII fill plus a row-generation increment.

Changes:

- `internal/cellfill.zeroCellsAVX2` now zeroes the contiguous `40*n` byte
  range with 32-byte stores (4x-unrolled, then 32-byte loop, overlapping final
  store) instead of one 32-byte plus one 8-byte store per cell. It uses 1.25
  stores per cell instead of 2. `Zero/n=120`: 95.42 ns -> 47.55 ns (-50.17%,
  p=0.000); `Zero/n=240`: 183.0 ns -> 95.44 ns (-47.85%). `Zero/n=1` has a
  two-store fast path so small erases do not pay the loop setup (4.98 ->
  4.61 ns, p=0.000).
- New `cellfill.FillASCIIRunes` writes only the Rune field of each cell. It
  is used only when a wrap-triggered `lineFeed` just scrolled a row that was
  filled with the erase style and that blank template exactly equals the
  template printASCII is about to write. This is tracked by a function-local
  `freshBlank` flag; non-default attributes, links, semantic/protected flags
  or horizontally restricted scrolls fall back to the existing full fill.
  Style-only backgrounds that equal `eraseStyle()` are still eligible because
  rune-only writes preserve those style fields. `FillASCIIRunes/n=120` costs
  42.28 ns versus 134.4 ns for a full-template `FillASCII`.
- Hoisted the invariant `Cell` template, `eraseStyle` comparison and
  `IsDefault` check out of the per-row loop (the template comparison alone
  showed 200 ms/5.87 s in the prior profile). This took the final run from
  191.1 us/op to 180.9 us/op.
- Added `internal/cellfill/bench_test.go` (Fill, FillASCII, FillASCIIRunes,
  Zero across sizes 1..240). Added regression tests for zero tails, the
  rune-only kernel, partial writes, background styles, non-matching styled
  templates and scroll-region columns in `ascii_fresh_blank_test.go`.

Checks after the final edit: `go test ./...`, `go test -tags purego ./...`,
`go vet ./...`; cross-builds for linux/arm64, linux/riscv64 and windows/386.
`go test -race ./...` could not run because CGO is unavailable. arm64 and
riscv64 use the word fallback for the new rune kernel and were not benchmarked
here.

Risks / rollback: the rune-only API is internal and assumes non-Rune fields
already match the desired template; the only production caller establishes
that with the scroll-written blank row. `freshBlank` is local to one
`printASCII` call and invalidated whenever the template does not match. If a
regression appears, revert the `freshBlank` branch in `Screen.printASCII`
first (keeps the independent zero-kernel speedup), or revert both the
`FillASCIIRunes` kernel and the zero-kernel change. In one microbenchmark
comparison the unchanged `FillASCII/n=8` moved +6% (11.7 -> 12.5 ns, p=0.001);
n=120/n=240 were not significant in the final 10-sample comparison. End to
end, the new path removes far more work than that code-placement-size noise.


## Concurrent-safe Terminal (2026-12-22)

- Added one `sync.RWMutex` on Terminal, shared by its primary and alternate
  Screens. Every exported Terminal and Screen method now gets a write lock for
  mutations or a read lock for reads; the generated wrappers call private
  `locked*` implementations. The Parser now receives `terminalHandler`, which
  calls those unlocked implementations because Terminal.Write already holds the
  write lock. Internal lock re-entry was removed, and CopyCursorFrom/
  CopyCursorFromHyperlink lock two terminals in address order (with a self-copy
  shortcut).
- Added `ReadView` leases: `Terminal.AcquireReadView`/`Release` (pooled, for
  zero-allocation hot paths) and `Terminal.WithReadView` (scoped callback).
  `render.Capture` now takes one `ReadView` lease per frame, so its rows are
  copied under one read lock instead of borrowing terminal cells after
  per-row locks. An earlier callback-only render integration added two
  allocations per capture (and broke FrameBuffer's 0 allocs); the pooled
  lease removed those and restored the allocation counts.
- Interface helpers such as search and selection can be run on a ReadView
  inside `WithReadView` when sharing a Terminal with writers. Direct
  `HistoryRowRef` and `Screen.Row` results stay caller-serialized, as now
  documented on those methods.
- Callbacks, ResponseWriter, and WithHistoryRow callbacks execute while the
  lock is held; docs state that they must not re-enter Terminal or Screen.
  `WithReadView`/read-lease holders must not call locked methods either.

Validation: full `go test ./...`, `go test -tags purego ./...`, `go vet`, and
cross-builds for linux/arm64, linux/riscv64 and windows/386 passed. New
`TestTerminalConcurrentWriteAndRead`, `TestTerminalConcurrentResize`,
`TestTerminalConcurrentCopyCursor`, `TestTerminalWithReadViewConsistentAcrossResize`
and `render.TestCaptureConcurrentWithWrites` stress writers, readers, setters,
resize, ref readers and cross-terminal copies. `go test -race` could not build
in this environment: the installed MinGW gcc exits 1 while compiling Go's
runtime/cgo support, so no race-detector result is claimed.

Performance, same Xeon Gold 6240, Go 1.27.4:

| Benchmark | Pre-lock copy, same session | Concurrent-safe | Result |
|---|---:|---:|---|
| `BenchmarkTerminalASCII` | 180.9 us/op (20 samples) | 179.3 us/op (10 samples) | unchanged within noise, 0 allocs/op |
| `render.Capture` | 57.2-59.2 us | 56.7-57.6 us | not significant in both orders |
| `render.TrackerCapture` | 64.7-65.0 us | 67.8-68.8 us | +4.8% to +5.8% |
| `render.TrackerCaptureChanged` | 66.9-69.8 us | 72.6-76.4 us | +8.5% to +9.4% |

The pre-lock column is a copy of the tree from just before the lock refactor,
benchmarked in the same run and then again in reverse order. Tracker captures
remain a little slower (n=10, p<0.01) from taking the read lease while scanning
the diff; Capture is unchanged. Allocation counts stayed equal after the pooled
lease (Capture 3, TrackerCapture 4, FrameBufferCapture/BufferedTrackerCapture
0 allocs/op; B/op in capture benchmarks rose about 0.2% from 194.0Ki to
194.4KiB). TerminalASCII allocs/op stays 0.

Risks / rollback: code that re-enters a Terminal from a Callback, ResponseWriter
or WithHistoryRow callback now deadlocks instead of racing; this is documented.
A ReadView lease must always be released exactly once; prefer WithReadView if
in doubt. The concurrency layer is isolated to locked wrappers, the unlocked
method bodies, six files of lock plumbing, the handler wrapper and ReadView;
reverting those files restores the previous serial Terminal API. The
interfaces of existing methods are unchanged, and copying a Terminal/Screen
value remains unsupported because the shared mutex is not copy-safe.
