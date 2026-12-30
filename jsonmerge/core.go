package jsonmerge

import (
	"strings"

	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/core"
	"github.com/structuredmerge/structuredmerge-go/internal/corebridge"
)

// JSON families run on the core kernel.json nested profile.
var coreProfile = corebridge.Profile{ProviderID: "kernel.json", ProfileID: "kernel.json.nested.v1", Family: "json"}

// Strict JSON uses the json grammar; JSONC and JSON5 use the json5 grammar.
func parserLanguage(dialect JSONDialect) string {
	if dialect == DialectJSON {
		return "json"
	}
	return "json5"
}

// JSONFeatureProfileInfo reports the dialects the core profile declares.
func JSONFeatureProfileInfo() JSONFeatureProfile {
	dialects := []JSONDialect{}
	for _, dialect := range corebridge.ProfileDialects(coreProfile.ProfileID) {
		dialects = append(dialects, JSONDialect(dialect))
	}
	return JSONFeatureProfile{
		Family:            coreProfile.Family,
		SupportedDialects: dialects,
		SupportedPolicies: []astmerge.PolicyReference{destinationPreferredArrayPolicy()},
	}
}

// ParseJSONWithLanguagePack analyzes source with core's tree-sitter-language-pack parser.
func ParseJSONWithLanguagePack(source string, dialect JSONDialect) astmerge.ParseResult[JSONAnalysis] {
	result, err := corebridge.Execute(corebridge.Request{Profile: coreProfile, Dialect: string(dialect),
		ParserLanguage: parserLanguage(dialect), Policy: corebridge.AnalyzePolicy(),
		Sources: map[core.SourceRole]string{core.SourceRoleSource: source}})
	if err != nil {
		return astmerge.ParseResult[JSONAnalysis]{OK: false, Diagnostics: corebridge.Failure(err)}
	}
	if !result.Ok {
		diagnostics := corebridge.Diagnostics(result)
		for index := range diagnostics {
			if diagnostics[index].Category == astmerge.CategoryParseError {
				diagnostics[index].Message = "tree-sitter-language-pack reported syntax errors for json."
			}
		}
		return astmerge.ParseResult[JSONAnalysis]{OK: false, Diagnostics: diagnostics}
	}
	owners, err := corebridge.Owners(result)
	if err != nil {
		return astmerge.ParseResult[JSONAnalysis]{OK: false, Diagnostics: corebridge.Failure(err)}
	}
	analysis := JSONAnalysis{Dialect: dialect, AllowsComments: dialect != DialectJSON,
		NormalizedSource: source, RootKind: RootScalar, Owners: []JSONOwner{}}
	for _, owner := range owners {
		if owner.Kind == "root" {
			switch strings.TrimSpace(source[owner.Span.Range.StartByte:owner.Span.Range.EndByte])[:1] {
			case "{":
				analysis.RootKind = RootObject
			case "[":
				analysis.RootKind = RootArray
			}
			continue
		}
		projected := JSONOwner{Path: owner.Path, OwnerKind: JSONOwnerKind(owner.Kind)}
		if owner.MatchKey != nil {
			projected.MatchKey = *owner.MatchKey
		}
		analysis.Owners = append(analysis.Owners, projected)
	}
	return astmerge.ParseResult[JSONAnalysis]{OK: true, Diagnostics: []astmerge.Diagnostic{}, Analysis: &analysis}
}

// MergeJSON merges template into destination with core's source-preserving
// template-into-current merge2: destination values and arrays win, template-only
// members are added, and invalid input fails closed.
func MergeJSON(templateSource string, destinationSource string, dialect JSONDialect) astmerge.MergeResult[string] {
	return MergeJSONWithOptions(templateSource, destinationSource, dialect, astmerge.MergeOptions{})
}

// MergeJSONWithOptions merges template into destination with explicit two-way options.
func MergeJSONWithOptions(templateSource string, destinationSource string, dialect JSONDialect, options astmerge.MergeOptions) astmerge.MergeResult[string] {
	result, err := corebridge.Execute(corebridge.Request{Profile: coreProfile, Dialect: string(dialect),
		ParserLanguage: parserLanguage(dialect), Policy: corebridge.Merge2PolicyWithOptions(options),
		Sources: map[core.SourceRole]string{core.SourceRoleIncoming: templateSource, core.SourceRoleCurrent: destinationSource}})
	if err != nil {
		return astmerge.MergeResult[string]{OK: false, Diagnostics: corebridge.Failure(err), Policies: []astmerge.PolicyReference{}}
	}
	if !result.Ok || result.Output == nil {
		return astmerge.MergeResult[string]{OK: false, Diagnostics: corebridge.Diagnostics(result), Policies: []astmerge.PolicyReference{}}
	}
	return astmerge.MergeResult[string]{OK: true, Diagnostics: corebridge.Diagnostics(result), Output: result.Output,
		Policies: []astmerge.PolicyReference{destinationPreferredArrayPolicy()}}
}
