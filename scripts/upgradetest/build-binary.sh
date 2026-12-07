#!/usr/bin/env bash
# Builds the infinited binary of a release tag in a temporary git worktree, so
# the working copy is never touched, and prints its path. A binary already built
# for that tag is reused.
#
# Usage: scripts/upgradetest/build-binary.sh <tag> <out-dir>
#
# A tag missing from the local repository is fetched from the public repository.
#
# Environment: UPGRADE_FROM_BINARY, when set, is printed instead of building;
# RELEASES_REPO, the repository to fetch tags from (default
# https://github.com/42chain/infinite.git).
set -euo pipefail

TAG=${1:?release tag}
OUT=${2:?output directory}
ROOT=$(cd "$(dirname "$0")/../.." && pwd)

if [[ -n "${UPGRADE_FROM_BINARY:-}" ]]; then
	echo "$UPGRADE_FROM_BINARY"
	exit 0
fi

mkdir -p "$OUT"
BIN=$(cd "$OUT" && pwd)/infinited-$TAG
if [[ -x "$BIN" ]]; then
	echo "$BIN"
	exit 0
fi

if ! git -C "$ROOT" rev-parse -q --verify "refs/tags/$TAG^{commit}" >/dev/null; then
	REPO=${RELEASES_REPO:-https://github.com/42chain/infinite.git}
	echo "build-binary: fetching $TAG from $REPO" >&2
	DEPTH=()
	[[ "$(git -C "$ROOT" rev-parse --is-shallow-repository)" == true ]] && DEPTH=(--depth=1)
	git -C "$ROOT" fetch --no-tags ${DEPTH[@]+"${DEPTH[@]}"} "$REPO" "refs/tags/$TAG:refs/tags/$TAG" >&2
fi

WORKTREE=$(mktemp -d)
trap 'git -C "$ROOT" worktree remove --force "$WORKTREE" >/dev/null 2>&1 || true' EXIT
echo "build-binary: building $TAG in a temporary worktree" >&2
git -C "$ROOT" worktree add --detach "$WORKTREE" "refs/tags/$TAG" >/dev/null 2>&1

# The release is built with its own Makefile, as it was released: since the
# rebase on upstream with the target build-infinited, before it with build.
if grep -q '^build-infinited:' "$WORKTREE/Makefile"; then
	TARGET=build-infinited
else
	TARGET=build
fi
make -C "$WORKTREE" "$TARGET" BUILDDIR="$WORKTREE/build" >&2
mv "$WORKTREE/build/infinited" "$BIN"
echo "$BIN"
