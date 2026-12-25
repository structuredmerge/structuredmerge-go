#!/usr/bin/env bash
# Vendor the alef-generated Go binding from structuredmerge core into core/.
#
# alef generates packages/go with module path
# github.com/structuredmerge/structuredmerge-go/core, so the binding belongs
# here. It is copied as a package of this module (the generated go.mod is
# dropped) so `go install .../cmd/smorg-go@...` needs no replace directive and
# no separate core/ module tag. Generated files are copied verbatim.
#
# Usage: workspace-scripts/sync_core_binding.sh /path/to/structuredmerge [commit]
# Defaults to the commit already pinned in core/CORE_COMMIT.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
core_repo="${1:?usage: $0 /path/to/structuredmerge [commit]}"
commit="${2:-$(cat "$root/core/CORE_COMMIT")}"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
git -C "$core_repo" archive "$commit" packages/go | tar -x -C "$tmp"

find "$root/core" -mindepth 1 ! -name CORE_COMMIT ! -path "$root/core/.lib*" -delete
(cd "$tmp/packages/go" && rm -f go.mod go.sum && cp -R . "$root/core/")
git -C "$core_repo" rev-parse "$commit^{commit}" > "$root/core/CORE_COMMIT"
echo "core/ synced to $(cat "$root/core/CORE_COMMIT")"
