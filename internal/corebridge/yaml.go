//go:build smcore

package corebridge

import (
	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/core"
)

// MergeYAMLTemplate merges template into destination with core's
// merge_yaml_template (yaml-merge on its tree-sitter-language-pack backend).
func MergeYAMLTemplate(template, destination string) astmerge.MergeResult[string] {
	result, err := core.MergeYamlTemplate(template, destination, defaultLimits)
	if err != nil {
		return astmerge.MergeResult[string]{OK: false, Diagnostics: Failure(err)}
	}
	diagnostics := make([]astmerge.Diagnostic, 0, len(result.Diagnostics))
	for _, record := range result.Diagnostics {
		diagnostics = append(diagnostics, astmerge.Diagnostic{Severity: astmerge.DiagnosticSeverity(record.Severity),
			Category: astmerge.DiagnosticCategory(record.Category), Message: record.Message, Path: derefString(record.Path)})
	}
	policies := make([]astmerge.PolicyReference, 0, len(result.Policies))
	for _, policy := range result.Policies {
		policies = append(policies, astmerge.PolicyReference{Surface: astmerge.PolicySurface(policy.Surface), Name: policy.Name})
	}
	return astmerge.MergeResult[string]{OK: result.Ok, Diagnostics: diagnostics, Output: result.Output, Policies: policies}
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
