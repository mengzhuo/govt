#!/usr/bin/env bash
# Run the Go toolchain with workspace-local caches.
#
# Some sandboxed environments deny writes to the default GOPATH module cache,
# which makes standard-library package resolution fail. Keeping GOPATH and the
# build cache inside the checkout avoids that.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"
if command -v cygpath >/dev/null 2>&1; then
	win="$(cygpath -w "$root")"
else
	win="$root"
fi

export GOPATH="$win/.gopath"
export GOMODCACHE="$win/.gopath/pkg/mod"
export GOCACHE="$win/.gocache"

exec go "$@"
