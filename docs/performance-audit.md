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
| Screen.scrollbackBytes | unused wrapper | removed |

A fast path for simple CSI ... m sequences was prototyped and measured; it did
not improve colored throughput, so it was reverted rather than kept as a
second parsing path.

## Retest

| Path | Baseline | After |
|---|---:|---:|
| BenchmarkTerminalASCII | ~252 MB/s | ~260 MB/s, 0 allocs/op |
| Colored output | ~66 MB/s | ~67-69 MB/s |
| Erase line | ~62 MB/s | ~70 MB/s |
| 80k scrollback, no cap | ~29 MB/s | ~29 MB/s |
| 80k scrollback, 1 MiB cap | ~71 MB/s | ~64-71 MB/s |

TestTerminalWriteStringNoAlloc pins WriteString at 0 allocs/call.

## Risks / follow-ups

- unsafe.StringData views are only valid for the synchronous call. Both call
  sites consume the bytes before returning; do not store the slice.
- Cell remains 56 bytes because Cell.Combining []rune is public API. Moving to
  a compact grapheme pointer would cut row/scroll bandwidth but needs a
  major-version API break and a full migration.
- Existing benchmarks still use the pre-1.24 b.N form. New benchmarks should
  use b.Loop; migrating the old set is mechanical but is test-only work.
