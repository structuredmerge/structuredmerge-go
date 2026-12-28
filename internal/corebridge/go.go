package corebridge

import (
	"fmt"
	"go/parser"
	"go/scanner"
	"go/token"
	"strings"

	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/core"
	"github.com/structuredmerge/structuredmerge-go/internal/gohost"
)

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

// packageClause is the package clause of a file, or nothing when it has none
// that parses: the kernel then reports the file.
func packageClause(source string) string {
	file, err := parser.ParseFile(token.NewFileSet(), "source.go", source, parser.PackageClauseOnly)
	if err != nil {
		return ""
	}
	return "package " + file.Name.Name + "\n\n"
}

// MergeGoTemplate sends both revisions to the kernel using the requested parser.
func MergeGoTemplate(template, destination, dialect, backend string) astmerge.MergeResult[string] {
	backendID, err := GoParserBackend(backend)
	if err != nil {
		return astmerge.MergeResult[string]{Diagnostics: Failure(err)}
	}
	templateSnippet, destinationSnippet := isGoSnippet(template), isGoSnippet(destination)
	snippet := templateSnippet && destinationSnippet
	bom := ""
	switch {
	case snippet:
		if strings.HasPrefix(destination, utf8BOM) {
			bom = utf8BOM
		}
		template = snippetPackage + strings.TrimPrefix(template, utf8BOM)
		destination = snippetPackage + strings.TrimPrefix(destination, utf8BOM)
	case templateSnippet:
		// A snippet belongs to the package of the file it goes into.
		template = packageClause(destination) + strings.TrimPrefix(template, utf8BOM)
	case destinationSnippet:
		destination = packageClause(template) + strings.TrimPrefix(destination, utf8BOM)
	}
	result, err := Execute(Request{
		Profile: Go, Dialect: dialect, ParserBackend: backendID, Policy: Merge2Policy(),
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
