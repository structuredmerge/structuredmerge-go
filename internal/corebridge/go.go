package corebridge

import (
	"fmt"
	"go/scanner"
	"go/token"
	"strings"

	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/core"
	"github.com/structuredmerge/structuredmerge-go/internal/gohost"
)

var goProfile = Profile{ProviderID: "kernel.go", ProfileID: "kernel.go.owners.v1", Family: "go"}

func GoParserBackend(backend string) (string, error) {
	switch backend {
	case "kreuzberg-language-pack":
		return parserID("go")
	case "go-parser":
		return gohost.GoParser()
	case "go-dst":
		return gohost.GoDST()
	default:
		return "", fmt.Errorf("unsupported Go backend %q", backend)
	}
}

const snippetPackage = "package structuredmergesnippet\n\n"
const utf8BOM = "\uFEFF"

func isGoSnippet(source string) bool {
	fset := token.NewFileSet()
	file := fset.AddFile("source.go", fset.Base(), len(source))
	var lexer scanner.Scanner
	lexer.Init(file, []byte(source), nil, scanner.ScanComments)
	for {
		_, kind, _ := lexer.Scan()
		if kind != token.COMMENT && kind != token.SEMICOLON {
			return kind != token.PACKAGE
		}
	}
}

// MergeGoTemplate sends both revisions to the kernel using the requested parser.
func MergeGoTemplate(template, destination, dialect, backend string) astmerge.MergeResult[string] {
	parser, err := GoParserBackend(backend)
	if err != nil {
		return astmerge.MergeResult[string]{Diagnostics: Failure(err)}
	}
	snippet := isGoSnippet(template) && isGoSnippet(destination)
	bom := ""
	if snippet {
		if strings.HasPrefix(destination, utf8BOM) {
			bom = utf8BOM
		}
		template = snippetPackage + strings.TrimPrefix(template, utf8BOM)
		destination = snippetPackage + strings.TrimPrefix(destination, utf8BOM)
	}
	result, err := Execute(Request{
		Profile: goProfile, Dialect: dialect, ParserBackend: parser, Policy: Merge2Policy(),
		Sources: map[core.SourceRole]string{core.SourceRoleIncoming: template, core.SourceRoleCurrent: destination},
	})
	if err != nil {
		return astmerge.MergeResult[string]{Diagnostics: Failure(err)}
	}
	if result.Ok && result.Output != nil && snippet {
		body, found := strings.CutPrefix(*result.Output, snippetPackage)
		if !found {
			return astmerge.MergeResult[string]{Diagnostics: Failure(fmt.Errorf("core changed the synthetic Go package"))}
		}
		result.Output = core.Ptr(bom + body)
	}
	return astmerge.MergeResult[string]{OK: result.Ok, Output: result.Output, Diagnostics: Diagnostics(result)}
}
