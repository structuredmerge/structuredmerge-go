//go:build !smcore

package jsonmerge

import "github.com/structuredmerge/structuredmerge-go/astmerge"

func coreUnavailable() []astmerge.Diagnostic {
	return []astmerge.Diagnostic{{Severity: astmerge.SeverityError, Category: astmerge.CategoryUnsupportedFeature,
		Message: "jsonmerge requires the StructuredMerge core binding; build with the smcore tag."}}
}

// JSONFeatureProfileInfo is empty without the core binding.
func JSONFeatureProfileInfo() JSONFeatureProfile {
	return JSONFeatureProfile{Family: "json", SupportedDialects: []JSONDialect{}, SupportedPolicies: []astmerge.PolicyReference{}}
}

func ParseJSONWithLanguagePack(string, JSONDialect) astmerge.ParseResult[JSONAnalysis] {
	return astmerge.ParseResult[JSONAnalysis]{OK: false, Diagnostics: coreUnavailable()}
}

func MergeJSON(string, string, JSONDialect) astmerge.MergeResult[string] {
	return astmerge.MergeResult[string]{OK: false, Diagnostics: coreUnavailable(), Policies: []astmerge.PolicyReference{}}
}
