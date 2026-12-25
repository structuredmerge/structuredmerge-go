//go:build smcore

// Command prepare-core-grammars downloads the tree-sitter grammars that
// cached-only core parsers need before the tests run. The vendored core
// binding smoke test registers a cached-only JSON parser, which fails closed
// when the grammar is not already in the language-pack cache.
package main

import (
	"fmt"
	"os"

	"github.com/structuredmerge/structuredmerge-go/core"
	"github.com/structuredmerge/structuredmerge-go/internal/corebridge"
)

func main() {
	result, err := corebridge.Execute(corebridge.Request{
		Profile:        corebridge.Profile{ProviderID: "kernel.json", ProfileID: "kernel.json.nested.v1", Family: "json"},
		Dialect:        "json",
		ParserLanguage: "json",
		Policy:         corebridge.AnalyzePolicy(),
		Sources:        map[core.SourceRole]string{core.SourceRoleSource: "{}\n"},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "prepare json grammar: %v\n", err)
		os.Exit(1)
	}
	if !result.Ok {
		fmt.Fprintf(os.Stderr, "prepare json grammar: %v\n", corebridge.Diagnostics(result))
		os.Exit(1)
	}
	fmt.Println("core grammars ready: json")
}
