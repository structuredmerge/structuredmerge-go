#!/usr/bin/env bash
# Download the grammars core-backed packages parse with, using core's own
# preparer (tree-haver's `prepare_grammar`, built by build_core_ffi.sh). It
# loads each grammar through the normal language-pack loader and retries failed
# downloads, so tests that use cached-only parsers find the grammar present.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
preparer="$(find "$root/core/.lib" -name prepare_grammar -type f | head -n 1)"
if [[ -z "$preparer" ]]; then
  echo "core/.lib has no prepare_grammar; run workspace-scripts/build_core_ffi.sh" >&2
  exit 1
fi
for language in json json5 yaml; do
  "$preparer" "$language"
done
