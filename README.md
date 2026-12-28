# StructuredMerge Go

StructuredMerge Go provides Go packages for building merge-aware tools that need
portable structured-merge contracts without leaving the Go runtime.

The module includes the core AST/review contracts, parser substrate support,
format-specific merge libraries, binary/ZIP planning helpers, provider adapters,
and a Go packaging recipe library.

Project links:

- Website: <https://structuredmerge.org>
- Implementations: <https://structuredmerge.org/implementations.html>
- Specification: <https://github.com/structuredmerge/structuredmerge-spec>
- Shared fixtures: <https://github.com/structuredmerge/structuredmerge-fixtures>

## Behavioral Authority

The mature Ruby implementation is the StructuredMerge behavioral golden
master. This Go implementation is a conformance consumer and currently lags
Ruby in behavior and defect fixes. Shared specifications and fixtures are
portable evidence admitted from reviewed Ruby behavior; historical Go behavior
does not override Ruby when they disagree.

Names containing `parity` describe only the dimensions asserted by their cited
fixtures. They do not claim complete behavioral equivalence with Ruby unless a
versioned conformance profile explicitly says so.

## Package Family

StructuredMerge Go is a layered package family. The lower layers provide parser,
range, AST, merge, and template contracts; format packages apply those contracts
to specific languages and data formats; provider packages bind a format family
to a parser or serializer; workflow packages package Go module maintenance and
Git-driver behavior.

Package README files in other implementations link to their root package-family
guide. The Go implementation uses this root inventory because its packages live
inside one module.

The family is intentionally layered:

- [`treehaver`][go-treehaver] provides parser portability, backend discovery, byte ranges, and runtime capability reporting.
- [`astmerge`][go-astmerge] provides the cross-format merge substrate: shared contracts, diagnostics, review state, and execution reports.
- Family packages such as [`markdownmerge`][go-markdownmerge], [`yamlmerge`][go-yamlmerge], and [`tomlmerge`][go-tomlmerge] own parser-neutral behavior for one format family.
- Provider packages such as [`goldmarkmerge`][go-goldmarkmerge], [`goccygoyamlmerge`][go-goccygoyamlmerge], and [`pigeontomlmerge`][go-pigeontomlmerge] bind those families to concrete Go parser libraries.

| Package | Layer | What it provides |
| --- | --- | --- |
| [`treehaver`][go-treehaver] | Parser substrate | Parser backend registry, byte ranges, node wrappers, source locations, and binary tree contracts. |
| [`astmerge`][go-astmerge] | Merge substrate | AST merge contracts, diagnostics, planning, review, replay, and nested merge vocabulary. |
| [`asttemplate`][go-asttemplate] | Template substrate | Template/session transport contracts. |
| [`astcrispr`][go-astcrispr] | Structured edits | AST edit recipes for generated blocks and template-owned regions. |
| [`astmergegit`][go-astmergegit] | Git integration | Merge-driver, diff-driver, conflict inspection, and language registry plumbing for `smorg-go`. |
| [`plainmerge`][go-plainmerge] | Text | Plain-text fallback contracts. |
| [`jsonmerge`][go-jsonmerge] | JSON and JSONC | Object/array-aware JSON merge behavior using [tree-sitter-language-pack][tree-sitter-language-pack] where selected. |
| [`yamlmerge`][go-yamlmerge] | YAML | YAML-family merge contracts. |
| [`tomlmerge`][go-tomlmerge] | TOML | TOML-family merge contracts. |
| [`markdownmerge`][go-markdownmerge] | Markdown | Markdown-family merge contracts. |
| [`rubymerge`][go-rubymerge] | Ruby source | Ruby source merge contracts. |
| [`gomerge`][go-gomerge] | Go source | Go source merge contracts. |
| [`rustmerge`][go-rustmerge] | Rust source | Rust source merge contracts. |
| [`typescriptmerge`][go-typescriptmerge] | TypeScript source | TypeScript source merge contracts. |
| [`binarymerge`][go-binarymerge] | Binary | Binary tree planning contracts. |
| [`zipmerge`][go-zipmerge] | Archives | ZIP archive planning helpers. |
| [`goccygoyamlmerge`][go-goccygoyamlmerge] | YAML provider | Uses [`goccy/go-yaml`][goccy-go-yaml] as the YAML parser/emitter provider path. |
| [`pigeontomlmerge`][go-pigeontomlmerge] | TOML provider | Uses [Pigeon][pigeon] generated parser code as the TOML provider path. |
| [`goldmarkmerge`][go-goldmarkmerge] | Markdown provider | Uses [Goldmark][goldmark] as the Markdown parser provider path. |
| [`goparsermerge`][go-goparsermerge] | Go provider | Uses the Go standard library [`go/parser`][go-parser] provider path. |
| [`godstmerge`][go-godstmerge] | Go provider | Uses [`go-dst`][go-dst] for decorator-preserving Go source edit projection. |
| [`kettlegomodder`][go-kettlegomodder] | Recipe tooling | Go module maintenance and package recipe helpers. |

[go-treehaver]: https://github.com/structuredmerge/structuredmerge-go/tree/main/treehaver
[go-astmerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/astmerge
[go-asttemplate]: https://github.com/structuredmerge/structuredmerge-go/tree/main/asttemplate
[go-astcrispr]: https://github.com/structuredmerge/structuredmerge-go/tree/main/astcrispr
[go-astmergegit]: https://github.com/structuredmerge/structuredmerge-go/tree/main/astmergegit
[go-plainmerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/plainmerge
[go-jsonmerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/jsonmerge
[go-yamlmerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/yamlmerge
[go-tomlmerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/tomlmerge
[go-markdownmerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/markdownmerge
[go-rubymerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/rubymerge
[go-gomerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/gomerge
[go-rustmerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/rustmerge
[go-typescriptmerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/typescriptmerge
[go-binarymerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/binarymerge
[go-zipmerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/zipmerge
[go-goccygoyamlmerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/goccygoyamlmerge
[go-pigeontomlmerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/pigeontomlmerge
[go-goldmarkmerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/goldmarkmerge
[go-goparsermerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/goparsermerge
[go-godstmerge]: https://github.com/structuredmerge/structuredmerge-go/tree/main/godstmerge
[go-kettlegomodder]: https://github.com/structuredmerge/structuredmerge-go/tree/main/kettlegomodder
[tree-sitter-language-pack]: https://github.com/xberg-io/tree-sitter-language-pack
[goccy-go-yaml]: https://github.com/goccy/go-yaml
[pigeon]: https://github.com/mna/pigeon
[goldmark]: https://github.com/yuin/goldmark
[go-parser]: https://pkg.go.dev/go/parser
[go-dst]: https://github.com/dave/dst

## Install

```sh
go get github.com/structuredmerge/structuredmerge-go
```

Import only the packages your tool needs:

```go
import (
	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/jsonmerge"
)
```

## Command

The Go implementation ships the implementation-specific `smorg-go` command. Use
that name in git configuration unless a package manager or local install has
provided a `smorg` symlink.

Package-manager formulas may expose the selected implementation as `smorg`.
For a local user-created symlink:

```sh
ln -s "$(command -v smorg-go)" ~/.local/bin/smorg
```

```sh
git config merge.smorg-go.driver 'smorg-go merge-driver %O %A %B %P'
git config diff.smorg-go.command 'smorg-go diff-driver'
smorg-go conflicts diff path/to/file-with-conflicts.go
smorg-go languages --gitattributes
```

`merge-driver` updates Git's `%A` file by default, or writes to `--output` when
used outside git. `diff-driver` accepts both the two-argument local form and the
seven- or nine-argument forms Git passes to external diff commands.
`conflicts diff` reports conflict-marker regions in a file that already contains
Git conflict markers.

Semantic merge-driver coverage is fixture-backed for JSON and for the first Go
source-language slice. Other language and format paths are git-compatible
command surfaces without semantic driver coverage.

## Packages

Core:

- [`treehaver`](https://github.com/structuredmerge/structuredmerge-go/tree/main/treehaver) - parser substrate, byte ranges, backend adapters, and binary tree contracts.
- [`astmerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/astmerge) - AST merge contracts, diagnostics, planning, review, replay, and nested-merge vocabulary.
- [`asttemplate`](https://github.com/structuredmerge/structuredmerge-go/tree/main/asttemplate) - template/session transport contracts.

Format libraries:

- [`plainmerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/plainmerge)
- [`jsonmerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/jsonmerge)
- [`yamlmerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/yamlmerge)
- [`tomlmerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/tomlmerge)
- [`markdownmerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/markdownmerge)
- [`rubymerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/rubymerge)
- [`gomerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/gomerge)
- [`rustmerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/rustmerge)
- [`typescriptmerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/typescriptmerge)
- [`binarymerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/binarymerge)
- [`zipmerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/zipmerge)

Provider and recipe libraries:

- [`goccygoyamlmerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/goccygoyamlmerge)
- [`pigeontomlmerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/pigeontomlmerge)
- [`goldmarkmerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/goldmarkmerge)
- [`goparsermerge`](https://github.com/structuredmerge/structuredmerge-go/tree/main/goparsermerge)
- [`kettlegomodder`](https://github.com/structuredmerge/structuredmerge-go/tree/main/kettlegomodder)

## Portability

The Go packages are developed against the shared StructuredMerge fixtures.
Those fixtures encode portable behavior derived from the Ruby golden master and
reviewed for cross-runtime use. Conformance checks live in package tests and in
the shared spec/fixture tooling rather than in a static status document.

## Development

Common checks:

- `mise run check`
- `go test ./...`

The tree-sitter backend path uses the released
[`tree-sitter-language-pack`][tree-sitter-language-pack] Go binding behind the
`tspack` build tag.

Package `core` is the alef-generated Go binding for the StructuredMerge Rust
core, vendored verbatim from core's `packages/go` at the commit in
`core/CORE_COMMIT` (refresh with `workspace-scripts/sync_core_binding.sh`).
Every format package and the Git driver merge through core's one recursive walk;
Go keeps parsing helpers, reports and command-line handling, not a merge engine
of its own. The `smcore` build tag selects core's own helpers for template
classification and source processing. No native core artifacts are published yet, so `mise run check` first builds
`structuredmerge-core-ffi` at the pinned commit into `core/.lib/` (needs Rust;
set `STRUCTUREDMERGE_CORE_SRC` to reuse a local core checkout).
