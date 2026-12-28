package astmergegit

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/core"
	"github.com/structuredmerge/structuredmerge-go/gomerge"
	"github.com/structuredmerge/structuredmerge-go/internal/corebridge"
)

// family is how the kernel merges one language: its profile, and the grammar
// that reads it.
type family struct {
	profile corebridge.Profile
	dialect string
	grammar string
}

var families = map[string]family{
	"bash":       {corebridge.Bash, "bash", "bash"},
	"c":          {corebridge.C, "c", "c"},
	"cpp":        {corebridge.CPP, "cpp", "cpp"},
	"csharp":     {corebridge.CSharp, "csharp", "csharp"},
	"gemfile":    {corebridge.Ruby, "gemfile", "ruby"},
	"go":         {corebridge.Go, "go", "go"},
	"java":       {corebridge.Java, "java", "java"},
	"javascript": {corebridge.JavaScript, "javascript", "javascript"},
	"json":       {corebridge.GitJSON, "json", "json"},
	"json5":      {corebridge.GitJSON, "json5", "json5"},
	"jsonc":      {corebridge.GitJSON, "jsonc", "json5"},
	"markdown":   {corebridge.Markdown, "markdown", "markdown"},
	"python":     {corebridge.Python, "python", "python"},
	"rbs":        {corebridge.RBS, "rbs", "rbs"},
	"ruby":       {corebridge.Ruby, "ruby", "ruby"},
	"rust":       {corebridge.Rust, "rust", "rust"},
	"text":       {corebridge.Text, "text", "text"},
	"toml":       {corebridge.TOML, "toml", "toml"},
	"tsx":        {corebridge.TypeScript, "tsx", "tsx"},
	"typescript": {corebridge.TypeScript, "typescript", "typescript"},
	"yaml":       {corebridge.YAML, "yaml", "yaml"},
}

var languageAliases = map[string]string{
	"c#": "csharp", "c++": "cpp", "golang": "go", "js": "javascript", "json with comments": "jsonc",
	"jsx": "javascript", "md": "markdown", "plain": "text", "plaintext": "text", "sh": "bash",
	"shell": "bash", "text/plain": "text", "yml": "yaml",
}

var languageExtensions = map[string]string{
	".bash": "bash", ".c": "c", ".cc": "cpp", ".cjs": "javascript", ".cpp": "cpp", ".cs": "csharp",
	".cts": "typescript", ".cxx": "cpp", ".gemspec": "ruby", ".go": "go", ".h": "cpp", ".hh": "cpp",
	".hpp": "cpp", ".hxx": "cpp", ".java": "java", ".js": "javascript", ".json": "json",
	".json5": "json5", ".jsonc": "jsonc", ".jsx": "javascript", ".markdown": "markdown",
	".md": "markdown", ".mjs": "javascript", ".mts": "typescript", ".py": "python", ".pyi": "python",
	".rake": "ruby", ".rb": "ruby", ".rbs": "rbs", ".rs": "rust", ".sh": "bash", ".toml": "toml",
	".ts": "typescript", ".tsx": "tsx", ".yaml": "yaml", ".yml": "yaml",
}

// NormalizeLanguage names the family that merges a file: the language when it
// is one, else what the path says, else plain text.
func NormalizeLanguage(language string, pathName string) string {
	named := strings.ToLower(strings.TrimSpace(language))
	if alias, ok := languageAliases[named]; ok {
		named = alias
	}
	if _, ok := families[named]; ok {
		return named
	}
	if filepath.Base(pathName) == "Gemfile" {
		return "gemfile"
	}
	if found, ok := languageExtensions[strings.ToLower(filepath.Ext(pathName))]; ok {
		return found
	}
	return "text"
}

// Merge3 merges three revisions of a file with the kernel's recursive walk. An
// input its parser rejects is merged as text, unless the fallback policy is
// "none" or "full-file".
func Merge3(request Merge3Request) Merge3Response {
	language := NormalizeLanguage(request.Language, request.PathName)
	chosen := families[language]
	if language == "json" {
		if dialect, ok := families[request.Dialect]; ok && dialect.profile == corebridge.GitJSON {
			chosen = dialect
		}
	}
	return merge3(request, chosen, "", "tree-sitter-language-pack")
}

// Merge3GoWithBackend selects a Go parser while keeping the same kernel walk.
func Merge3GoWithBackend(request Merge3Request, backend gomerge.GoBackend) Merge3Response {
	parser, err := corebridge.GoParserBackend(string(backend))
	if err != nil {
		return failureResponse(request, corebridge.Failure(err))
	}
	return merge3(request, families["go"], parser, string(backend))
}

func merge3(request Merge3Request, chosen family, parser string, backend string) Merge3Response {
	// The walk always keeps the sources' own bytes, so a caller can only ask for that.
	switch request.RenderPolicy {
	case "", "canonical", "source-preserving":
	default:
		return failureResponse(request, corebridge.Failure(fmt.Errorf("unsupported render policy %q", request.RenderPolicy)))
	}
	switch request.FallbackPolicy {
	case "", "none", "line", "local", "full-file":
	default:
		return failureResponse(request, corebridge.Failure(fmt.Errorf("unsupported fallback policy %q", request.FallbackPolicy)))
	}
	policy := core.ThreeWayMergePolicy{RenderPolicy: "source-preserving"}
	if request.ConflictMarkerSize > 0 {
		policy.ConflictMarkerSize = core.Ptr(uint64(request.ConflictMarkerSize))
	}
	result, err := corebridge.Execute(corebridge.Request{
		Profile: chosen.profile, Dialect: chosen.dialect, ParserLanguage: chosen.grammar, ParserBackend: parser,
		Policy: core.NewOperationPolicyMerge3(policy),
		Sources: map[core.SourceRole]string{
			core.SourceRoleBase: request.BaseSource, core.SourceRoleOurs: request.OursSource,
			core.SourceRoleTheirs: request.TheirsSource,
		},
	})
	if err != nil {
		return failureResponse(request, corebridge.Failure(err))
	}
	diagnostics, rejected := revisionDiagnostics(result)
	if rejected && (request.FallbackPolicy == "none" || request.FallbackPolicy == "full-file") {
		// The caller asked for no text merge of such an input.
		for index := range diagnostics {
			diagnostics[index].Severity = astmerge.SeverityError
		}
		return failureResponse(request, diagnostics)
	}
	identity := parser
	if identity == "" {
		identity = "tree-haver"
	}
	report := renderReportWithBackend(request, "core_walk", backend, identity)
	response := Merge3Response{
		OK: result.Ok, MergedSource: result.Output, ConflictedSource: result.ConflictedOutput,
		Conflicts:   []Merge3Conflict{},
		Diagnostics: diagnostics, Fallbacks: []string{}, Profile: profileReport(request),
		RenderReport: report, CoreResult: result,
	}
	for _, conflict := range result.Conflicts {
		if record := conflict.Canonical; record != nil {
			item := Merge3Conflict{ConflictID: record.ID, Category: strings.TrimPrefix(record.Code, "merge.")}
			if record.Subject != nil && record.Subject.StructuralPath != nil {
				item.Path = *record.Subject.StructuralPath
			}
			if record.Message != nil {
				item.Message = *record.Message
			}
			response.Conflicts = append(response.Conflicts, item)
		}
	}
	if result.Verification != nil {
		response.ReparseAfterRender = result.Verification.OutputReparsed
	}
	if result.Output != nil {
		response.FormattingPreservation = sourceFragmentFormattingReport(request, *result.Output)
	}
	response.SecondaryFormattingMetrics = secondaryFormattingMetricsForRetention(response.FormattingPreservation.LineDiffScore)
	response.DefaultDriverEvaluation = defaultDriverEvaluation(response.FormattingPreservation, response.ReparseAfterRender, report)
	return response
}

// revisionDiagnostics names the revision each parse error is about, and
// reports whether there is one.
func revisionDiagnostics(result *core.OperationResult) ([]astmerge.Diagnostic, bool) {
	diagnostics := corebridge.Diagnostics(result)
	rejected := false
	for index, record := range result.Diagnostics {
		if index >= len(diagnostics) || diagnostics[index].Category != astmerge.CategoryParseError {
			continue
		}
		rejected = true
		if record.Canonical != nil && len(record.Canonical.SourceRefs) == 1 {
			diagnostics[index].Message = fmt.Sprintf("%s parse error: %s",
				record.Canonical.SourceRefs[0].Role, diagnostics[index].Message)
		}
	}
	return diagnostics, rejected
}
