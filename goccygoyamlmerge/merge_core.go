//go:build smcore

package goccygoyamlmerge

import (
	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/internal/corebridge"
	"github.com/structuredmerge/structuredmerge-go/yamlmerge"
)

// mergeYAMLTemplate runs the merge on core's merge_yaml_template.
func mergeYAMLTemplate(templateSource, destinationSource string, dialect yamlmerge.YAMLDialect) astmerge.MergeResult[string] {
	if dialect != yamlmerge.DialectYAML {
		return astmerge.MergeResult[string]{OK: false, Diagnostics: []astmerge.Diagnostic{unsupportedFeature("Unsupported YAML dialect.")}}
	}
	return corebridge.MergeYAMLTemplate(templateSource, destinationSource)
}
