#!/usr/bin/env bash
# Build structuredmerge-core-ffi at the commit pinned in core/CORE_COMMIT and
# place the shared library where core/binding.go's cgo preamble looks
# (core/.lib/<platform>/). No native core artifacts are published yet, so this
# is how both local checks and CI obtain the library.
#
# Also builds core's own grammar preparer (tree-haver's `prepare_grammar`
# example, the one core CI and the TypeScript repo run) next to the library, so
# grammars are downloaded by the same code everywhere.
#
# Env:
#   STRUCTUREDMERGE_CORE_SRC  existing core checkout to build from (must contain
#                             the pinned commit); default: a cached clone
#   CARGO_TARGET_DIR          honored as usual
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
commit="$(cat "$root/core/CORE_COMMIT")"

case "$(uname -s)-$(uname -m)" in
  Darwin-arm64) platform=macos-arm64 lib=libstructuredmerge_core_ffi.dylib ;;
  Linux-x86_64) platform=linux-x86_64 lib=libstructuredmerge_core_ffi.so ;;
  Linux-aarch64 | Linux-arm64) platform=linux-aarch64 lib=libstructuredmerge_core_ffi.so ;;
  *) echo "unsupported platform $(uname -s)-$(uname -m)" >&2; exit 1 ;;
esac

dest="$root/core/.lib/$platform"
stamp="$dest/CORE_COMMIT"
if [[ -f "$dest/$lib" && -x "$dest/prepare_grammar" && -f "$stamp" && "$(cat "$stamp")" == "$commit" ]]; then
  echo "core ffi already built for $commit"
  exit 0
fi

src="${STRUCTUREDMERGE_CORE_SRC:-$root/tmp/core-src}"
if [[ ! -e "$src/.git" ]]; then
  git clone --filter=blob:none --no-checkout https://github.com/structuredmerge/structuredmerge.git "$src"
fi
if ! git -C "$src" cat-file -e "$commit^{commit}" 2>/dev/null; then
  git -C "$src" fetch --filter=blob:none origin "$commit"
fi
worktree="$root/tmp/core-build"
rm -rf "$worktree"
mkdir -p "$worktree"
# -m: git archive stamps every file with the commit time. A pin older than the
# last local build would look unchanged to cargo and link the previous sources.
git -C "$src" archive "$commit" | tar -x -m -C "$worktree"

target="${CARGO_TARGET_DIR:-$root/tmp/core-target}"
(cd "$worktree" && CARGO_TARGET_DIR="$target" cargo build --locked --release -p structuredmerge-core-ffi &&
  CARGO_TARGET_DIR="$target" cargo build --locked --release -p tree-haver --example prepare_grammar)
mkdir -p "$dest"
cp "$target/release/$lib" "$dest/$lib"
cp "$target/release/examples/prepare_grammar" "$dest/prepare_grammar"
echo "$commit" > "$stamp"
rm -rf "$worktree"
echo "core ffi $commit -> core/.lib/$platform/$lib"
