//go:build smcore

package yamlmerge

import (
	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/internal/corebridge"
)

// mergeYAMLTemplate runs the merge on core's merge_yaml_template.
func mergeYAMLTemplate(templateSource, destinationSource string, dialect YAMLDialect) astmerge.MergeResult[string] {
	if dialect != DialectYAML {
		return astmerge.MergeResult[string]{OK: false, Diagnostics: []astmerge.Diagnostic{unsupportedFeature("Unsupported YAML dialect.")}}
	}
	return corebridge.MergeYAMLTemplate(templateSource, destinationSource)
}
