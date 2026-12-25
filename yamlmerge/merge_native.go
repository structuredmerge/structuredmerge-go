//go:build !smcore

package yamlmerge

import "github.com/structuredmerge/structuredmerge-go/astmerge"

// mergeYAMLTemplate runs the native merge on the language-pack parser.
func mergeYAMLTemplate(templateSource, destinationSource string, dialect YAMLDialect) astmerge.MergeResult[string] {
	return MergeYAMLWithParser(templateSource, destinationSource, dialect, func(source string, parseDialect YAMLDialect) astmerge.ParseResult[YAMLAnalysis] {
		return ParseYAMLWithBackend(source, parseDialect, BackendKreuzberg)
	})
}
