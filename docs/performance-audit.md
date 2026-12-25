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

## History-log hot paths and decode regression fix (2026-12-24)

Follow-up to the v0.8.4 scrollback storage change. Baseline is tag v0.8.4
(15069f3), checked out in a temporary worktree and benchmarked immediately
before/after on the same Xeon Gold 6240 with Go 1.27.4:
`go test . ./search ./selection -run '^$' -bench
'BenchmarkTerminalASCII|BenchmarkFindTerminal|BenchmarkTextHistoryRange|BenchmarkAdjust|BenchmarkTextBlankTail'
-benchmem -benchtime=100ms -count=10`.

| Benchmark | v0.8.4 | after | change |
|---|---:|---:|---:|
| `TerminalASCII` | 1710 us, 51.4 MiB/s | 411 us, 214 MiB/s | -76% time, +316% B/s (p=0.000) |
| `FindTerminal` miss | 1751.6 us, 929 allocs | 346.6 us, 8 allocs | -80.2% time (p=0.000) |
| `FindTerminal` hit | 2118.4 us, 939 allocs | 626.1 us, 18 allocs | -70.5% time (p=0.000) |
| `selection.TextHistoryRange` | 519.8 us, 407 allocs | 53.0 us, 6 allocs | -89.8% time (p=0.000) |
| `selection.Adjust` | 964.8 us, 812 allocs | 9.3 us, 4 allocs | -99.0% time (p=0.000) |
| `selection.TextBlankTail` | 4.79 us, 5 B, 1 alloc | 4.33 us, 53 B, 3 allocs | faster; small allocation regression |

The original v0.8.3 TerminalASCII baseline was ~182 us / 505 MB/s. The history
log is still slower than that (encode work every scroll), but memory remains
much lower than the dense-row design. Further gains need avoiding per-row
encode work (hot-row tier) rather than micro-optimising this path.

Changes:

- `historyRowCodec.appendPlainASCII`: detects default-style ASCII rows with
  masked 64-bit word checks, pre-sizes the text buffer, and writes text bytes
  directly. It emits no spans for those rows (the log's empty-span form).
  `historylog.AppendLineBytes` now has a single-pass spanless ASCII validation
  path; a trusted `AppendASCIIBytes` is used only by the codec after
  validation. Invalid/non-ASCII/styled rows still take the generic encoder.
- `HistoryRowLen`, `HistoryRowWrapped`, `RowID`, `RowPrompt` on both
  Terminal and ReadView now read `historylog` metadata directly; they no
  longer decode a dense row just to inspect metadata.
- `ReadView.HistoryRowInto(row, scratch)` decodes a cold row into a reusable
  scratch slice and returns it. `ReadView` also exposes HistoryRowLen and
  HistoryRowWrapped. `search.FindTerminal` acquires one read lease for a
  terminal scan and uses one scratch row; selection's `TextTrim`/`Adjust`
  use a scratchHistory wrapper (release accepted). `render.Capture` decodes
  cold rows directly into its flat frame cell storage, so deep-history
  FrameBuffer captures stay at 0 allocs/op.
- `rowRing` now takes a mutex only around decode-cache fills. Before this,
  read methods held only Terminal's RLock while `At` wrote cache slots on a
  miss, which could race between two readers. `rowRing` also no longer
  allocates a `[]Row` backing array with capacity `limit` when the cache only
  uses <= 32 entries: 10k-row retained memory drops from 2.55/3.68/2.61/4.24
  MiB to 1.69/2.82/2.15/3.78 MiB for short/full/rich/CJK fixtures (together
  with dropping redundant spans for plain rows).
- Regression tests: `TestAppendPlainASCIIRejectsNonDefaultCells`,
  `TestHistoryRowMetadataColdNoAlloc`, `TestReadViewHistoryRowIntoReuse`,
  `render.TestFrameBufferCaptureDeepHistoryNoAllocs`.

Validation: `go test ./...`, `go test -tags purego ./...`, `go vet ./...`,
gocyclo >25 gate and linux/arm64 + linux/riscv64 cross-builds pass.
The local `-race` toolchain remains unavailable (MinGW gcc fails), so the
cache-mutex change is backed by code reasoning plus existing concurrent
stress tests rather than a race-detector run.

Risks: the ASCII fast path depends on the 40-byte Cell word layout already
checked by TestCellSize and now by field-rejection tests; any future Cell layout
change must update it. Selection now reuses a cell buffer across sequential
rowCells calls, which assumes the current immediate-consume pattern; tests
cover the selection API. A ReadView's HistoryRowRef/HistoryRowInto slices are
valid only within its lease. Expect TextBlankTail's small wrapper allocations
until scratchHistory itself is pooled or specialized away.

## Decode-free history reads and streaming reflow (second pass)

This pass removes the remaining places where code that only needs text, one
cell, byte lengths, link metadata, or reflow input still called
`rowRing.At` and materialised a dense []Cell row.

Changes:

- New `historytext.go`: `appendHistoryRowText` reconstructs exactly the text
  `rowText(decodedRow)` would return from a log line's UTF-8 bytes and spans
  (styled runs, wide+continuation pairs, combining runs, style-only blank
  columns and trailing blank trimming); `historyRowTextLen` is its
  allocation-free length counterpart; `historyCellFromLog` decodes one cell
  without visiting the rest of the row. `HistoryRowText`, `ScrollbackLine`,
  `HistoryLine`, `HistoryCell` and `ScrollbackCell` now use them for cold rows.
  `HistoryRowText` pre-sizes an owned byte buffer and converts it to a string
  without a second copy (one allocation per returned string, the minimum for
  a owning API). A regression test compares every direct result with
  `decodeHistoryRow` + `rowText` on plain, styled, wide, combining, linked,
  wrapped and styled-blank rows.
- `historylog.AppendLineTo(dst, i)` appends a line's UTF-8 bytes directly to a
  caller buffer (chunk-spanning text included). Public
  `Terminal.AppendHistoryText(dst)` / `Screen.AppendHistoryText(dst)` join all
  history rows with newlines without per-row strings. With enough destination
  capacity an `AllocsPerRun` test reports zero allocations.
- Byte-bookkeeping paths (`scrollbackBytes`, `rebuildScrollbackBytes`,
  `pushScrollback` tracking, `trimScrollbackBytes`,
  `lockedSetScrollbackMaxBytes`) use `historyRowTextLen` (+ its newline) instead
  of decoding. Trimming uses a metadata-only `rowRing.DropFront`; `KeepLast`
  and `Truncate` skip decoding dropped rows when the drop callback is nil.
- `pruneLinks` collects `Span.Link` values from each scrollback line instead of
  scanning decoded cells.
- `resizeReflow` now calls `reflowScreenRows`: it reads scrollback rows with
  `decodeHistoryRowInto` into a single scratch slice, keeps only one logical
  line's cells live at a time and rewraps as each logical line ends. The old
  dense `reflowAllRows`/`collectReflowLines`/`reflowLines` helpers were
  removed. In `resizePlain`, reflow-free width resize and rows pulled from
  scrollback use scratch decode when the width changes; if only row count
  changes, the existing dense pull path is retained (the pulled row becomes
  live screen storage, so it must be owned).
- Lifetime docs on RowView / HistoryRowRef / WithHistoryRow / ReadView were
  rewritten: scrollback views are decoded on demand into the bounded cache (or
  caller scratch), visible-screen views alias the live grid, and both are
  borrowed only for the documented lifetime. Added tests for two simultaneous
  borrows across a cache-slot collision, an owned `HistoryRow` copy surviving
  write+resize, and a reused HistoryRowInto scratch invalidating its earlier
  view.

New benchmarks (`history_bench_test.go`, also run against a temporary v0.8.4
worktree with the same fixture):

| Benchmark | v0.8.4 | after | change |
|---|---:|---:|---:|
| `HistoryRowText2000` | 13.1 ms, 9.86 MB, 5923 allocs | ~0.38 ms, 160 KB, 2004 allocs | ~35x faster |
| `HistoryCell2000` | 12.1 ms, 9.70 MB, 3922 allocs | ~0.18 ms, 160 B, 2 allocs | ~68x faster |
| `ScrollbackBytes2000` | 13.2 ms, 9.70 MB, 3922 allocs | ~0.054 ms, 160 B, 2 allocs | ~245x faster |
| `ReflowHistory2000` (two resizes) | 100.4 ms, 73.3 MB, 27874 allocs | ~28.4 ms, 19.2 MB, 8187 allocs | ~3.5x faster |
| `AppendHistoryText2000` | n/a (new API) | ~0.107 ms, zero allocs with reused dst | — |

The remaining 2004 allocations in HistoryRowText2000 are one owned string per
call; the remaining 19 MB in ReflowHistory2000 is the new output row/cell
storage produced by rewrap (old scrollback text encoding is no longer
duplicated into dense input rows). Timings vary across runs on this shared
Xeon (an earlier after run measured ~0.22 ms text and ~13 ms reflow);
allocations were stable. Local `-race` remains unavailable.

## Mode tables and OSC 8 link allocation (2026-12-24)

Baseline v0.8.6 versus current, same Xeon Gold 6240 / Go 1.27.4. Five samples
with benchstat (100ms benchtime); temporary v0.8.6 worktree used the same new
benchmark files. New benchmarks: `mode/table_bench_test.go`,
`osc_links_bench_test.go`, plus checks in
`osc_links_optimization_test.go`, `render/links_snapshot_test.go`, and
`mode/modes_test.go`.

| Benchmark | before | after | change |
|---|---:|---:|---:|
| `ValuesReadWrite` | 72.32 ns | 27.01 ns | -62.65% |
| `ValuesFirstUse` | 3015 ns, 12 allocs, 1.195 KiB | 45.2 ns, 0 allocs | -98.5% |
| `ValuesReset` | 2040 ns | 5.704 ns | -99.72% |
| `ModeFromInt` (42 supported modes) | 1066 ns | 70.9 ns | -93.35% |
| `OSC8UniqueLinks/64` | 183.4 us, 196.9 KiB | 85.6 us, 96.8 KiB | -53.3% time, -50.8% memory |
| `OSC8UniqueLinks/256` | 1.705 ms, 1.60 MiB | 270.7 us, 175.1 KiB | -84.1% time, -89.1% memory |
| `OSC8UniqueLinks/1024` | 23.46 ms, 23.33 MiB, 7498 allocs | 1.130 ms, 520.3 KiB, 3152 allocs | -95.2% time, -97.8% memory |
| `HyperlinksAfterInsert` (512 links, snapshot every 16) | 7.48 ms, 5.99 MiB | 975.6 us, 608.3 KiB | -87.0% time, -89.8% memory |

`p=0.008, n=5` for all changed entries. First-use allocation is now zero; the
remaining allocations in the link benchmarks are parser/URI strings and the
caller-requested snapshot maps themselves.

Implementation:

- `entries` is now an array and `modeIndexByMode` is a direct `[1<<16]uint8`
  index table (entry index + 1, zero unrecognized). `modeFromTag`,
  `ModeFromInt` and `DefaultConfigurable` use it; `modesByTag` is removed.
- `mode.Values` stores supported current/default/saved flags in 64-bit
  bitsets. Unsupported modes keep old semantics via lazily allocated
  `modeOverflow` maps and are covered by a compatibility test.
- `Terminal.links` is `[]hyperlink` indexed directly by link id (index 0
  reserved, zero `uri` = free). `linkFree` reuses cleared ids after a sweep,
  `linkCount` avoids scans, and `linksSinceSweep` counts creations instead of
  relying on the old monotonic `nextLink`.
- Link snapshot construction moved out of new-link insertion:
  `hyperlinks` is invalidated on changes and rebuilt under `linkSnapMu` only
  by `lockedHyperlinks` (the public `Hyperlinks()` path). Old maps are never
  mutated.
- `pruneLinks` reuses a `linkLive []bool` marks slice and scans link spans as
  before; removed slots are cleared and their `linkKeys` entries deleted
  without rebuilding maps.
- `render.captureReadView` uses an optional `HyperlinkURI` resolver (added to
  `ReadView`) to build `Frame.Hyperlinks` from the ids referenced by the
  captured rows when no full snapshot is cached. If a cached full snapshot is
  already valid it is reused (preserving the existing link-capture benchmark's
  zero-alloc fast path); if every live link is visible the capture warms that
  full snapshot. Custom SnapshotSource implementations fall back to their
  `Hyperlinks()` map. Frame field docs updated.
- Cursor copies allocate a local slot when the source id is absent in the
  destination; self-copies no longer delete dedupe keys. Link ID reuse after
  prune still keeps old snapshots unchanged.

Validation: go test ./..., go test -tags purego ./..., go vet ./...,
gocyclo >25 gate, linux/arm64 and linux/riscv64 cross-builds, and git diff
--check all pass. The existing render.BenchmarkTrackerCaptureLinks run against
v0.8.6 and after the hybrid cache change both land at ~61.5 us / 199 KB / 4
allocs, so the cached full-snapshot fast path avoids a render regression. Local
-race remains unavailable (MinGW cgo toolchain).
