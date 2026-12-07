#!/usr/bin/env bash
# Cut a govt release: bump Version, commit, tag and push.
#
# Usage:
#   scripts/release.sh [--check] [--no-push] [--yes] vX.Y.Z
#
# The release notes must already be committed in CHANGELOG.md as
#   ## [X.Y.Z] - YYYY-MM-DD
# and the worktree must be clean. --check validates everything without writing.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

usage() {
	sed -n '2,9p' "$0" | sed 's/^# \{0,1\}//'
	exit "$1"
}

check=0
push=1
assume_yes=0
version=""
for arg in "$@"; do
	case "$arg" in
	--check) check=1 ;;
	--no-push) push=0 ;;
	--yes|-y) assume_yes=1 ;;
	-h|--help) usage 0 ;;
	-*) echo "unknown option: $arg" >&2; usage 1 ;;
	*)
		if [ -n "$version" ]; then
			echo "only one version may be given" >&2
			usage 1
		fi
		case "$arg" in
		v*) version=$(printf '%s' "$arg" | cut -c2-) ;;
		*) version="$arg" ;;
		esac
		;;
	esac
done

if [ -z "$version" ]; then
	echo "missing version, for example: scripts/release.sh v0.5.4" >&2
	usage 1
fi
if ! [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
	echo "version must be semver without a leading v: got '$version'" >&2
	exit 1
fi

tag="v$version"
branch="$(git symbolic-ref --quiet --short HEAD || true)"
if [ -z "$branch" ]; then
	echo "refusing to release from a detached HEAD" >&2
	exit 1
fi

if [ -n "$(git status --porcelain)" ]; then
	echo "worktree is not clean; commit the release notes first" >&2
	git status --short >&2
	exit 1
fi

if ! grep -q "^## \[$version\] - " CHANGELOG.md; then
	echo "CHANGELOG.md has no '## [$version] - YYYY-MM-DD' section" >&2
	exit 1
fi

current_version="$(sed -n 's/^const Version = "\(.*\)"$/\1/p' parser.go)"
if [ -z "$current_version" ]; then
	echo "could not read const Version from parser.go" >&2
	exit 1
fi
if [ "$current_version" = "$version" ]; then
	echo "parser.go already reports version $version" >&2
	exit 1
fi

git fetch --quiet origin
if ! git merge-base --is-ancestor origin/main HEAD; then
	echo "origin/main is not an ancestor of HEAD; merge it before releasing" >&2
	exit 1
fi
if git rev-parse --quiet --verify "refs/tags/$tag" >/dev/null; then
	echo "local tag $tag already exists" >&2
	exit 1
fi
if [ -n "$(git ls-remote --tags origin "refs/tags/$tag")" ]; then
	echo "remote tag $tag already exists" >&2
	exit 1
fi

echo "release: $current_version -> $version on $branch"
echo "running tests and vet"
./scripts/go.sh test -count=1 ./...
./scripts/go.sh test -count=1 -tags purego ./...
./scripts/go.sh vet ./...

if [ "$check" = 1 ]; then
	echo "check passed; no files changed"
	exit 0
fi

if [ "$assume_yes" != 1 ]; then
	if [ ! -t 0 ]; then
		echo "refusing to publish without a terminal; pass --yes" >&2
		exit 1
	fi
	printf "push %s to origin/main and create tag %s? [y/N] " "$branch" "$tag"
	read -r reply
	case "$reply" in
	y|Y|yes|YES) ;;
	*) echo "aborted"; exit 1 ;;
	esac
fi

tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT
sed "s/^const Version = \"$current_version\"$/const Version = \"$version\"/" parser.go >"$tmp"
mv "$tmp" parser.go
trap - EXIT
gofmt -w parser.go

git add parser.go
git commit -m "release: $tag"
git tag -a "$tag" -m "govt $tag"

if [ "$push" = 1 ]; then
	git push origin HEAD:main
	git push origin "$tag"
	if [ "$branch" != "main" ]; then
		git push origin "HEAD:$branch"
	fi
	git fetch --quiet origin
	head="$(git rev-parse HEAD)"
	if [ "$(git rev-parse origin/main)" != "$head" ]; then
		echo "origin/main does not point at the release commit" >&2
		exit 1
	fi
	if [ "$(git rev-parse "$tag^{}")" != "$head" ]; then
		echo "tag $tag does not point at the release commit" >&2
		exit 1
	fi
	echo "released $tag at $head"
else
	echo "created local commit and tag $tag (not pushed)"
	echo "push with: git push origin HEAD:main && git push origin $tag"
fi
