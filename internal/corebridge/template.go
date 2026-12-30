package corebridge

import (
	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/core"
)

// The kernel profiles of families whose grammar TreeHaver loads itself.
var (
	Bash       = Profile{ProviderID: "kernel.bash", ProfileID: "kernel.bash.owners.v1", Family: "bash"}
	C          = Profile{ProviderID: "kernel.c", ProfileID: "kernel.c.declarations.v1", Family: "c"}
	CPP        = Profile{ProviderID: "kernel.cpp", ProfileID: "kernel.cpp.declarations.v1", Family: "cpp"}
	CSharp     = Profile{ProviderID: "kernel.csharp", ProfileID: "kernel.csharp.declarations.v1", Family: "csharp"}
	Go         = Profile{ProviderID: "kernel.go", ProfileID: "kernel.go.owners.v1", Family: "go"}
	GitJSON    = Profile{ProviderID: "kernel.git.json", ProfileID: "kernel.git.json.v1", Family: "json"}
	Java       = Profile{ProviderID: "kernel.java", ProfileID: "kernel.java.declarations.v1", Family: "java"}
	JavaScript = Profile{ProviderID: "kernel.javascript", ProfileID: "kernel.javascript.declarations.v1", Family: "javascript"}
	Markdown   = Profile{ProviderID: "kernel.markdown", ProfileID: "kernel.markdown.sections.v1", Family: "markdown"}
	Python     = Profile{ProviderID: "kernel.python", ProfileID: "kernel.python.native_declarations.v1", Family: "python"}
	RBS        = Profile{ProviderID: "kernel.rbs", ProfileID: "kernel.rbs.declarations.v1", Family: "rbs"}
	Ruby       = Profile{ProviderID: "kernel.ruby", ProfileID: "kernel.ruby.statements.v1", Family: "ruby"}
	Rust       = Profile{ProviderID: "kernel.rust", ProfileID: "kernel.rust.owners.v1", Family: "rust"}
	Text       = Profile{ProviderID: "kernel.text", ProfileID: "kernel.text.lines.v1", Family: "text"}
	TOML       = Profile{ProviderID: "kernel.toml", ProfileID: "kernel.toml.document.v1", Family: "toml"}
	TypeScript = Profile{ProviderID: "kernel.typescript", ProfileID: "kernel.typescript.owners.v1", Family: "typescript"}
	YAML       = Profile{ProviderID: "kernel.yaml.document", ProfileID: "kernel.yaml.document.v1", Family: "yaml"}
)

// MergeTemplate runs a directional kernel merge with the specified grammar.
func MergeTemplate(profile Profile, dialect, grammar, template, destination string, policies ...astmerge.PolicyReference) astmerge.MergeResult[string] {
	return MergeTemplateWithOptions(profile, dialect, grammar, template, destination, astmerge.MergeOptions{}, policies...)
}

// MergeTemplateWithOptions runs a directional kernel merge with explicit two-way options.
func MergeTemplateWithOptions(profile Profile, dialect, grammar, template, destination string, options astmerge.MergeOptions, policies ...astmerge.PolicyReference) astmerge.MergeResult[string] {
	result, err := Execute(Request{
		Profile: profile, Dialect: dialect, ParserLanguage: grammar, Policy: Merge2PolicyWithOptions(options),
		Sources: map[core.SourceRole]string{core.SourceRoleIncoming: template, core.SourceRoleCurrent: destination},
	})
	if err != nil {
		return astmerge.MergeResult[string]{Diagnostics: Failure(err)}
	}
	merged := astmerge.MergeResult[string]{OK: result.Ok, Output: result.Output, Diagnostics: Diagnostics(result)}
	if result.Ok {
		merged.Policies = policies
	}
	return merged
}
