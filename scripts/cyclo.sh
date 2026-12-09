#!/bin/sh
set -eu

if [ "$#" -gt 0 ]; then
	threshold=$1
else
	threshold=25
fi
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

out=$(mktemp)
trap 'rm -f "$out" "$out.next" "$out.files"' EXIT INT TERM

git ls-files '*.go' | grep -v '_test.go' | grep -v '^tests/' >"$out.files"
# shellcheck disable=SC2046
gocyclo -over "$threshold" $(cat "$out.files") >"$out" 2>&1 || true

allow="$root/scripts/cyclo-allow.txt"
if [ -f "$allow" ]; then
	while IFS= read -r name; do
		[ -z "$name" ] && continue
		case "$name" in
		\#*) continue ;;
		esac
		grep -v -F -- "$name" "$out" >"$out.next" 2>/dev/null || true
		mv "$out.next" "$out"
	done <"$allow"
fi

if [ -s "$out" ]; then
	echo "cyclomatic complexity > $threshold:"
	cat "$out"
	exit 1
fi
