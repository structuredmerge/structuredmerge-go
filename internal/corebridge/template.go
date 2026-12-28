package corebridge

import (
	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/core"
)

// MergeTemplate runs a directional kernel merge with the specified grammar.
func MergeTemplate(profile Profile, dialect, grammar, template, destination string, policy astmerge.PolicyReference) astmerge.MergeResult[string] {
	result, err := Execute(Request{
		Profile: profile, Dialect: dialect, ParserLanguage: grammar, Policy: Merge2Policy(),
		Sources: map[core.SourceRole]string{core.SourceRoleIncoming: template, core.SourceRoleCurrent: destination},
	})
	if err != nil {
		return astmerge.MergeResult[string]{Diagnostics: Failure(err)}
	}
	merged := astmerge.MergeResult[string]{OK: result.Ok, Output: result.Output, Diagnostics: Diagnostics(result)}
	if result.Ok {
		merged.Policies = []astmerge.PolicyReference{policy}
	}
	return merged
}
