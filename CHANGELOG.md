# Changelog

All notable changes to this project are documented here.

## [0.8.7] - 2026-12-25

### Performance

- `mode.Values` now stores current/default/saved supported modes in compact
  bitsets indexed by the mode table entry instead of three maps. First use is
  allocation-free (12 -> 0 allocs), Reset drops from ~2 us to ~6 ns, and hot
  read/write drops from ~72 ns to ~27 ns. Unrecognized modes retain the old
  permissive behavior through lazily allocated overflow maps.
- Mode lookup (`ModeFromInt`, `DefaultConfigurable`) uses a direct 64 KiB
  Mode-to-entry index table; `BenchmarkModeFromInt` drops from ~1066 ns to
  ~71 ns. The old `modesByTag` map and linear DefaultConfigurable scan are gone.
- OSC 8 link ids index a reusable `[]hyperlink` slot slice instead of a map.
  New links no longer copy the entire `hyperlinks` snapshot map (the old
  O(n^2) path); snapshots are built lazily when requested. `pruneLinks` reuses
  bool/slot buffers instead of allocating a live map, and deleted link slots
  and ids are reused. 1,024 unique OSC 8 links drop from ~23.5 ms / 23.3 MiB to
  ~1.13 ms / 0.52 MiB; 4,096 inserted links keep the slot slice bounded by the
  sweep interval.
- `render.Frame.Hyperlinks` for Terminal/ReadView sources uses the already
  cached full snapshot when one exists; when the snapshot is cold it is built
  at capture time only from link ids referenced by the captured visible rows
  through `ReadView.HyperlinkURI`. This avoids copying the full live table for
  every frame without slowing the cached common case. Custom SnapshotSource
  implementations keep using their `Hyperlinks()` map.

## [0.8.6] - 2026-12-24

### Performance

- Scrollback encoding fast path for plain default-style ASCII rows: skip span
  bookkeeping, validate cell words once, and append to the history log through
  a validated ASCII path. `BenchmarkTerminalASCII` improves from 1.70 ms/op
  (51.6 MiB/s) to about 0.41 ms/op (about 213 MiB/s) after v0.8.4, and plain
  rows no longer store a redundant span.
- Read row metadata (`HistoryRowLen`, `HistoryRowWrapped`, `RowID`,
  `RowPrompt`) directly from the history log without decoding cells.
- New `ReadView.HistoryRowInto` decodes a cold row into a caller-reused cell
  buffer. `search.FindTerminal` takes one read lease and reuses one scratch
  row; selection `TextTrim`/`Adjust` do the same. `render.Capture` decodes
  cold rows directly into its frame cell storage.
- Scratch-history scoping in selection now also covers `SelectWord`,
  `SelectLine`, `SelectAll`, `SelectOutput` and `LineIterator.Next`.
- The row-ring decode cache no longer reserves `limit` Row slots of capacity;
  10,000-row retained-memory benchmarks drop by another ~0.46 MiB.
- `HistoryRowText`, `ScrollbackLine`, `HistoryLine`, `HistoryCell` and
  `ScrollbackCell` decode scrollback text and single cells directly from
  `historylog` spans; they no longer materialise a dense row. On a 2,000-row
  fixture, `HistoryRowText` drops from ~13 ms / 9.9 MB to ~0.38 ms / 160 KB
  and `HistoryCell` from ~12 ms / 9.7 MB to ~0.18 ms with no per-row dense
  allocations.
- Added `AppendHistoryText` on Terminal/Screen and `historylog.AppendLineTo`:
  callers can export all history into a reused byte buffer with zero
  allocations when the destination has capacity. `HistoryRowText` now owns a
  single pre-sized string allocation per row rather than a builder copy too.
- Scrollback byte accounting (`ScrollbackBytes`, byte-limit trimming, rebuild)
  and OSC link pruning read log metadata/spans instead of decoding rows.
- Reflow streams scrollback rows through a reusable decode scratch and one
  logical-line cell buffer rather than building the full dense `[]Row` first.
  `BenchmarkReflowHistory2000` (two width changes) drops from ~100 ms /
  73 MB / 27.9k allocs to ~28 ms / 19 MB / 8.2k allocs. Plain (no-reflow)
  width resizing and pulled rows also use scratch decoding.
- Borrowed-view docs now describe decoded cache cells versus live-grid cells;
  new lifetime tests cover multiple borrows, cache-slot eviction, owned copies
  after mutation, and read-scratch invalidation on reuse.

### Fixed

- Serialize row-ring decode-cache fills with cacheMu; previously a cache miss
  wrote the cache while read methods held only the shared read lock.

## [0.8.4] - 2026-12-24

### Changed

- Scrollback storage is now a chunked UTF-8 text log with per-line metadata
  and style spans instead of a dense []Cell per row. A bounded decode cache
  and encode-time slice recycling keep steady-state allocation at zero, and
  10,000-row history drops from ~47 MiB to ~2.5-4.2 MiB in benchmarks.

## [0.8.3] - 2026-12-22

### Added

- `Callbacks.CursorVisibility` reports each actual DEC mode 25 (DECTCEM)
  cursor-visibility transition during a Write, including a hide/show pair
  whose net result is unchanged. It runs synchronously under the terminal
  lock like the other callbacks.

## [0.8.2] - 2026-12-22

### Added

- `render.BufferedTracker` captures frames into two alternating
  FrameBuffers, so after warm-up `Capture` allocates no row, cell or dirty
  storage (about 6.6 us, 0 allocs/op versus 62 us, 4 allocs/op for Tracker).
  The frame from capture N is invalidated by capture N+2; plain `Tracker`
  still returns retained-safe frames.
- `render.DiffInto` is `Diff` with caller-provided dirty scratch, reusing
  the slice when it has capacity.
- `Row.AppendText` and `Frame.AppendText` append row/frame text to a caller
  buffer, avoiding a per-row string allocation when assembling screen text.
- `Terminal.WithHistoryRow` and `Screen.WithHistoryRow` expose a borrowed
  `RowView` inside a callback whose scope bounds the alias; `HistoryRowText`
  reads one row's text without copying cells.

### Concurrency

- Terminal and its Screen values are now safe for concurrent use. They share
  one sync.RWMutex: mutating Terminal methods and Screen operations take the
  write lock, read accessors take the read lock, and the parser's internal
  handler uses unlocked implementations while Write holds the lock.
- New Terminal.WithReadView and AcquireReadView/Release provide a consistent
  read view under one read lock; render.Capture uses it, so a frame is read
  from one lock lease. CopyCursorFrom locks two terminals in address order.
- Callbacks, ResponseWriter, and WithHistoryRow callbacks run synchronously
  under the lock and must not re-enter Terminal or Screen. HistoryRowRef and
  Screen.Row still return borrowed storage and must be caller-serialized with
  writers; use HistoryRow or WithHistoryRow instead.

### Performance

- Plain ASCII that wraps and scrolls now skips rewriting the freshly cleared
  row template: `internal/cellfill.FillASCIIRunes` only stores each cell's
  Rune field when the scroll-created blank already matches the print template,
  and the invariant template is hoisted out of the loop. On the Xeon Gold
  6240, `BenchmarkTerminalASCII` improves from 273.6 us/op (321.3 MiB/s) to
  180.9 us/op (485.8 MiB/s): -33.9% time, +51.2% throughput, p=0.000
  (n=10+20), still 0 allocs/op.
- The AVX2 cell zero kernel clears the contiguous 40*n byte region with
  32-byte stores (1.25 stores/cell instead of 2): `Zero/n=120` goes from
  95.4 ns to 47.6 ns (-50.2%). A one-cell fast path avoids startup cost.

## [0.8.1] - 2026-12-18

### Fixed

- Re-using an OSC 8 `id=` with a different URI no longer aliases the old
  target: the reused id now resolves to the new URI while cells written
  earlier keep resolving to the URI they were printed with. The link key is
  now `id + uri`, matching xterm/VTE behavior.

### Performance

- `Terminal.Hyperlinks` is now a pure read of a copy-on-write immutable
  snapshot published when links change, so `render.Capture` and
  `Session.Snapshot` no longer rebuild a hyperlink map per frame
  (`BenchmarkTrackerCaptureLinks`: 4 allocs/op with a 60-link table, the
  same as a link-free frame); `sameTheme` short-circuits on pointer
  equality. Callers must no longer modify the returned map.

### Tooling

- The coverage job uses `-coverpkg=./...` so the black-box parity suite in
  `tests/` is attributed to the packages it exercises.
- Documentation sync: the English and Chinese README coverage wording now
  matches the measured figure and the new attribution, and a dead branch in
  the CSI cursor-move handler was dropped.

## [0.8.0] - 2026-12-14

### Tooling

- All production functions now meet the cyclomatic complexity gate of 25;
  `scripts/cyclo-allow.txt` has no baseline entries.
- CI runs a benchmark smoke job and uploads its output as an artifact.

### Added

- `Terminal.HistoryRowRef` and `Screen.HistoryRowRef` expose a read-only row
  view whose Cells slice aliases terminal storage, avoiding a cell copy when
  a renderer, search or selection reads a row immediately. Retained rows must
  still use `HistoryRow`.

- `render.FrameBuffer` reuses row, cell and dirty storage across repeated
  `Capture` calls for renderers that consume frames synchronously.
- `KeyEncoder.EncodeTo`, `MouseEncoder.EncodeTo`, `MouseEncoder.EncodeWithTo`
  and `KittySequence.EncodeTo` append encoded bytes to a caller-provided
  buffer, allowing allocation-free input encoding.

### Fixed

- `Session.Attach` no longer races with `Close` over helper-goroutine
  accounting or reads the terminal size outside the session lock;
  `Session.Resize` rejects invalid dimensions before mutating terminal state;
  `SetOnExit` fires a replacement callback registered after exit.
- `render.Diff` marks rows dirty when only `Cell.Semantic` or `Cell.Protected`
  changes.
- Case-insensitive `search` maps matches to cells through the folded rune's
  source column, fixing column numbers when lowercasing changes UTF-8 byte
  length (for example U+212A KELVIN SIGN).
- `Parser.Reset` preserves the OSC limit set by `SetMaxOSC`.
- Windows ConPTY waits for the child from one waiter goroutine and no longer
  closes the process handle while `Wait` is in flight; `Resize` and `Close`
  serialize pseudo-console use.
- Linux PTYs leave the slave on the default line discipline, keeping output
  newline translation and signal characters working.

### Changed

- Documented that `Session.Subscribe` callbacks must not call `Close`.
- The OSC 8 hyperlink table now sweeps unreferenced links whenever 1024 new
  links have been registered, so long sessions do not retain stale URIs.
- `Terminal.Hyperlinks` now returns an immutable snapshot shared by render
  frames instead of a fresh copy per call. Callers must not modify the
  returned map; copy it first if a mutable view is needed. It still returns
  nil when there are no links.

### Performance

- `render.Capture` copies all row cells into one backing slice and
  `Tracker.Capture` no longer allocates a second dirty slice: a 120x40
  capture drops from 43 to 3 allocs/op.
- Selection and search read history rows through `HistoryRowRef`; search no
  longer builds a per-row byte-to-column map or a per-row text string.
  `Selection.Text` over a blank tail drops from 30 to 1 alloc/op and 97 KiB
  to 5 B; a 100-row selection drops from 215 to 3 allocs/op; terminal
  history search matches drop from 3015 to 17 allocs/op.
- `Session` reuses its dispatcher callback slice, and `Terminal.Hyperlinks`
  reuses the terminal's immutable hyperlink snapshot instead of copying it
  for every frame.
- `Selection.Text` now builds its multi-row result in one output buffer,
  and the input encoders use append-based sequence building instead of
  `fmt.Sprintf` (F5 and SGR mouse press drop from 2 to 1 alloc/op).
- `FrameBuffer.Capture` reuses storage across captures (about 6 us and 0
  allocs/op versus about 56 us and 3 allocs/op for one-off `Capture`), and
  the new `EncodeTo` input APIs encode into a reused buffer with 0 allocs/op.
- Parser, terminal, screen, selection, input, keybind and mode dispatch code
  was split into focused helpers; every production function is now within
  the complexity limit without baseline exceptions.

## [0.7.0] - 2026-12-09

### Tooling

- CI now runs `gocyclo -over 25` on production files via `scripts/cyclo.sh`.
  Existing high-complexity functions are baselined in
  `scripts/cyclo-allow.txt`; remove entries when refactoring.
- Split `KeyEncoder.Encode` into composing, KeyNone, modifier, alt and
  ctrl helpers; `encodeSpecialKey` remains baselined for the next pass.
- Split SGR attribute/color handling so `Terminal.sgr` and `sgrAttr` stay at or
  below the complexity gate.

### Changed (breaking)

- Removed local `maxInt`/`minInt` helpers in favor of Go's built-in
  `max`/`min`.
- Struct fields were reordered for alignment and lower GC pointer prefixes.
  Positional composite literals of public structs must move to keyed fields.
- `render.Frame.Palette` is now `*govt.Palette`; `Row`/`RowView`/`render.Row`
  carry `Gen`; existing unkeyed Frame literals must be updated.
  `Cell` is now `Combining, Style, Rune, Link, Semantic, Protected, Wide, Cont`;
  SIMD cellfill writes the rune at offset 24.

### Performance

- Replaced fixed lookup maps in input encoding, DCS capabilities, charset
  translation, keybinding legacy names and mode tags with switch helpers;
  input no longer allocates inline maps per key event.
- DEC private modes use a fixed `[decModeCount]bool` indexed by a generated
  switch instead of `map[int]bool`, removing the per-terminal map allocation.
- ANSI modes (KAM/IRM/SRM/LNM) use switch-backed bool fields instead of a
  `map[int]bool`; unsupported modes are rejected by the same switch.
- SGR/DECRQSS and DA1 responses build directly with `strings.Builder`
  instead of `[]string` + `strings.Join`; `Mods.String` does the same.
- Preallocate known-cap slice builders in reflow, selection, keybind and input
  paths; rune encoding uses `utf8.AppendRune` instead of a string copy.
- `Session` uses RWMutex for terminal snapshots and subscriber reads;
  write paths keep exclusive locks. PTY and small state mutexes stay Mutex
  because their critical sections are pointer swaps.
- The default 256-color palette is now a shared immutable singleton;
  palette mutation is copy-on-write and `PaletteRef`/`render.Frame.Palette`
  share the snapshot without a 1 KiB copy.
- `render.Diff` fast-paths unchanged frame revisions, and
  `SetPaletteColor` now touches the terminal revision.
- Added `Row.Gen` generation stamps. `render.Row` carries them and
  `sameRow` fast-paths equal generations; row mutations via `markDirty` and
  reflow/blank constructors refresh the stamp.
- `rowRing` index wrap uses conditional add/sub instead of `%`, and
  `rowBlank` checks 64-bit words (masking Cell padding) instead of seven field
  comparisons per cell.
- `rowRing.SetRows` clears only the old live rows instead of the full configured
  capacity, and reflow reuses the active-row slice.
- `SetScrollbackMaxRows` skips the byte-cache rebuild when no byte budget is
  active.

## [0.6.3] - 2026-12-08

### Performance

- `ESC[3J` now preserves the scrollback ring and recycled cells instead of
  releasing and rebuilding it.
- `HistoryRowLen` and `HistoryRowWrapped` expose row metadata without copying
  a whole `HistoryRow`; selection uses them for wrap/length loops.
- Reflow reuses the active-row slice and preallocates its row output.

## [0.6.2] - 2026-12-08

### Added

- `Callbacks.SynchronizedOutput` fires when mode 2026 changes, so hosts do
  not need to poll `SynchronizedOutput()` after every write.
- `Options.SuppressXTVERSION` drops the `DCS >|govt` reply for shells that do
  not consume DCS responses.
- `Terminal.ScrollbackBytes` reports logical scrollback bytes on demand;
  `ReleaseScrollback` drops the ring and reused cell storage explicitly.

### Performance

- `ClearHistory` keeps the scrollback ring buffer and recycles row cells, so a
  clear/refill cycle does not reallocate the full history.
- `SetScrollbackMaxBytes` uses allocation-free `rowByteLen` instead of building
  a string per row; `Truncate`/`KeepLast` recycle dropped cells.
- `ScrollClear` uses the maintained `Row.Blank` flag (O(1) per row), and
  `RowPrompt` reads the row directly instead of cloning a full `HistoryRow`.
- Reflow keeps the scrollback ring's configured limit instead of shrinking it
  to the current row count; `rowRing.Reset` clears only live rows, not the
  configured capacity.

### Fixed

- Resizing while the active screen is blank no longer clears scrollback.

## [0.6.1] - 2026-12-08

### Performance

- arm64 cell fill/ASCII-fill/zero uses NEON; riscv64 and pure-Go use
  five-word 64-bit stores instead of per-cell scalar assignment.
- riscv64 ASCII scan processes 32-byte chunks and RGBA fill writes 8 pixels
  per iteration.
- Full-screen erase sets the blank flag directly per row instead of rescanning
  every cell; CSI 2J benefits most.

### Changed

- Ported Ghostty parity tests now live in the black-box `tests/` package.
  File names and test/helper identifiers drop the `ghostty` prefix. Public
  screen accessors (`Row`, `SetCursor`, `SetMargins`, `SetScrollMargins`)
  support the external test package.

### Fixed

- Completed the `Cell.Combining` migration in three test files. The v0.6.0
  tag contains the old test sources and fails to compile from a clean checkout;
  the next patch release ships the corrected tests.

## [0.6.0] - 2026-12-07

### Changed (breaking)

- `Cell` shrinks from 56 to 40 bytes. `Combining` is now `*Grapheme`, a
  fixed-capacity immutable payload; use `CombiningLen`, `CombiningAt`,
  `CombiningRunes`, `AppendCombining` or `NewGrapheme`.
- `internal/cellfill` moves to a 40-byte stride; its AVX2 fill/zero kernels
  were updated accordingly.
- Benchmarks use `b.Loop` (Go 1.24+) instead of the legacy `b.N` loop.

### Performance

- Compact cells reduce row-fill, scroll and erase bandwidth by ~29%.
- SIMD row writes/erases operate on 40-byte cells.
- `Terminal.WriteString` and `Session.WriteString` feed strings without a
  `[]byte` conversion; `Session.SendString` performs a single copy.
- SGR and line-feed hot paths no longer install a defer unless the allocator
  fault hook is active.
- Search selection and row text builders pre-grow and avoid per-rune string
  concatenation.

### Docs

- Added `docs/performance-audit.md` with baseline, profile evidence, changes,
  retest data and risks.

## [0.5.3] - 2026-12-07

### Performance

- Scrollback is now a fixed-capacity row ring instead of a shifting slice.
  Pushing a row is O(1) with no reallocation or bulk copy; `Row` storage is
  preallocated to the configured cap.
- ASCII rows track `HasWide`, so plain rows skip the per-cell wide-cell scan.
- Full-line erase sets the blank flag directly when protected cells cannot
  remain, avoiding a second scan of the row.
- Scrollback byte accounting is only maintained when a byte budget is set and
  uses an allocation-free UTF-8 length walk.

### Docs

- README performance numbers refreshed; keybind package documented.
- awesome-go submission notes updated for the v0.5.3 release.

## [0.5.2] - 2026-12-07

### Performance

- Scrollback eviction now advances the slice and appends instead of copying
  every remaining row, removing the O(rows) cost per scrolled line. At an
  80,000-row cap this restores throughput from 0.08 MB/s to ~25 MB/s.
- Scrollback byte accounting is cached, so byte-budget trimming no longer
  rescans the whole history on every pushed line.
- ASCII row writes and erases use AVX2 cell fill/zero kernels; `printASCII`
  marks a row dirty once per run instead of once per cell.
- `Parser.WriteString` avoids the `[]byte` conversion allocation.

### Fixed

- Scrollback byte cache is rebuilt after resize, reflow, trimming and clearing.

## [0.5.1] - 2026-12-06

### Added

- Ghostty parity test suite across parser, modes, SGR, OSC, DCS, device
  reports, tabstops, screen, terminal, selection and input encoding.
- `PageList`/`Page`/`Pin` page metadata with serials and generation bounds.
- `keybind` package with binding parsing, sequences, chains and reverse maps.

### Performance

- AVX2 ASCII cell filling and zero filling for row writes and erases.
- Fixed-capacity scrollback reuse: the scroll hot path no longer allocates.
- Zero-copy `Parser.WriteString`.

## [0.4.1] - 2026-12-03

### Fixed

- Legacy printable encoding now applies Shift, so Shift+2 produces `@` on a
  US layout. Hosts can override the layout with `ShiftedRune` or `Text`.

## [0.4.0] - 2026-12-03

### Added

- Linux PTY backend with raw mode, resize, process group hangup, exit codes
  and graceful close.

## [0.3.0] - 2026-12-03

### Added

- Kitty keyboard protocol and xterm modifyOtherKeys, with press/repeat/release,
  alternate keys, text reporting and a full KeyEvent model.
- Revision/RowID-bound selections with NewAt, ExtendAt, Resolve and Stale.
- Frame palette, default foreground/background, cursor color and hyperlink URIs.
- Session transport attach, bounded send queue, automatic query responses,
  process exit codes, OnExit and Wait.
- pty.Transport.Wait and a graceful ConPTY close window.

## [0.2.0] - 2026-12-03

### Added

- Integration packages: input, selection, render, search, session, pty, testkit.
- Core history accessors, Revision, logical RowID, default cursor configuration,
  and a terminal viewport API.
- Shared govt/mode state, read-only history/snapshot interfaces, and coalesced
  asynchronous session redraw dispatch.
- Windows ConPTY transport and AVX2 cell-style fill.

### Changed

- Renamed the module, root package and demo command from vt to govt.
- Input encoders depend only on govt/mode; render/search/selection use read-only interfaces.

## [0.1.0] - 2026-12-03

### Added

- Pure-Go DEC ANSI parser with UTF-8, C0/C1, CSI, OSC, DCS, SOS, PM, and APC.
- Terminal screen model with alternate screen, scrollback, margins, reflow,
  graphemes, wide cells, SGR styles, and xterm modes.
- govt/color palette, parsing, RGBA, fill, and alpha blending helpers.
- amd64 AVX2/SSE2, arm64 NEON, and optional arm64 SVE kernels with runtime
  dispatch and pure-Go fallbacks.
- riscv64 word-at-a-time ASCII scan and RGBA fill.
- govtplay demo command with plain, ANSI, and HTML output.
- CI, tests, fuzz target, examples, and benchmarks.
