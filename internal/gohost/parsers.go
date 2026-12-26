//go:build smcore

package gohost

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"runtime/debug"

	"github.com/dave/dst/decorator"
)

// GoParser registers the standard library's go/parser with core (once) and
// returns its provider ID.
func GoParser() (string, error) {
	return register(&host{id: GoParserID, pkg: "go/parser", version: goVersion(),
		parse: func(fset *token.FileSet, data []byte) (*ast.File, []ast.Decl, error) {
			file, err := parser.ParseFile(fset, "source.go", data, parser.ParseComments)
			if err != nil {
				return nil, nil, err
			}
			return file, file.Decls, nil
		}})
}

// GoDST registers github.com/dave/dst with core (once) and returns its
// provider ID. The declarations reported are dst's; byte positions come from
// the syntax tree dst decorated, which is the only place dst keeps them.
func GoDST() (string, error) {
	return register(&host{id: GoDSTID, pkg: "github.com/dave/dst", version: moduleVersion("github.com/dave/dst"),
		parse: func(fset *token.FileSet, data []byte) (*ast.File, []ast.Decl, error) {
			decorated := decorator.NewDecorator(fset)
			tree, err := decorated.Parse(data)
			if err != nil {
				return nil, nil, err
			}
			file, ok := decorated.Ast.Nodes[tree].(*ast.File)
			if !ok {
				return nil, nil, fmt.Errorf("go-dst kept no syntax tree for the file")
			}
			decls := make([]ast.Decl, 0, len(tree.Decls))
			for _, decl := range tree.Decls {
				positioned, ok := decorated.Ast.Nodes[decl].(ast.Decl)
				if !ok {
					return nil, nil, fmt.Errorf("go-dst kept no source position for a %T", decl)
				}
				decls = append(decls, positioned)
			}
			return file, decls, nil
		}})
}

func moduleVersion(path string) string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dependency := range info.Deps {
			if dependency.Path == path {
				return dependency.Version
			}
		}
	}
	return "unknown"
}
