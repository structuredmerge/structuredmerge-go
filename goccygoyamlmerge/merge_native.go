//go:build !smcore

package goccygoyamlmerge

import (
	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/yamlmerge"
)

// mergeYAMLTemplate runs the native merge on the goccy/go-yaml parser.
func mergeYAMLTemplate(templateSource, destinationSource string, dialect yamlmerge.YAMLDialect) astmerge.MergeResult[string] {
	return yamlmerge.MergeYAMLWithParser(templateSource, destinationSource, dialect, func(source string, parseDialect yamlmerge.YAMLDialect) astmerge.ParseResult[yamlmerge.YAMLAnalysis] {
		return ParseYAML(source, parseDialect)
	})
}
