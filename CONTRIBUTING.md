# Contributing

Thanks for improving govt. The project is a pure-Go terminal core; changes
should keep the public API small, documented, and dependency-free.

## Development setup

Requirements:

- Go 1.27 or newer
- No third-party dependencies

Run the standard checks:

~~~sh
go fmt ./...
go vet ./...
go test ./...
go test -tags purego ./...
~~~

On Windows, scripts/go.sh can keep the Go build and module caches inside the
workspace; it is optional for normal use.

Black-box parity tests live in tests/ (package govt_test, dot import of govt).
They exercise the public API only; keep new internal-state tests in the root
package next to the code they cover.

## Architecture and performance changes

- Parser, terminal state, and screen are separate layers. Keep protocol
  handling out of the renderer-facing screen API.
- The root govt package must not import peripheral packages. input must not
  import govt (only govt/mode), pty must not import govt, and session must not import
  pty; keep the dependency graph one-way.
- SIMD kernels live behind build tags and must have a pure-Go fallback.
- Keep assembly under internal/ascii or the color package; the root govt package
  stays pure Go.
- Test assembly kernels against the scalar implementation at multiple lengths,
  including tails and unaligned offsets.
- Run GOEXPERIMENT=simd GOOS=linux GOARCH=arm64 go build ./... when changing
  SVE code. SVE execution requires an arm64 Linux machine or a QEMU guest.
- Include benchmark numbers for hot-path changes and state the hardware.

## Releases

Releases are cut with scripts/release.sh. Prepare the CHANGELOG entry and
any README/docs changes first, commit them, then run:

~~~sh
scripts/release.sh --check v0.6.1   # validate without writing
scripts/release.sh --yes v0.6.1     # bump, test, tag and push
~~~

The script requires a clean worktree, an origin/main ancestor, an absent tag,
and a committed CHANGELOG section. It runs the normal and pure-Go test suites
plus vet, updates `const Version`, commits `release: vX.Y.Z`, creates an
annotated tag, and pushes main, the tag, and the current branch.

## Pull requests

Keep changes focused. Add tests for new parser sequences, modes, and API
behavior. Update README and package docs when the public API or supported
platforms change. By contributing, you agree that your contribution is
licensed under the MIT License.
