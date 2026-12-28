package gomerge

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/internal/corebridge"
	"github.com/structuredmerge/structuredmerge-go/treehaver"
)

type GoDialect string
type GoBackend string

const (
	DialectGo         GoDialect = "go"
	BackendTreeSitter GoBackend = "kreuzberg-language-pack"
	BackendGoParser   GoBackend = "go-parser"
	BackendGoDST      GoBackend = "go-dst"
)

type GoOwnerKind string

const (
	OwnerImport      GoOwnerKind = "import"
	OwnerPackage     GoOwnerKind = "package"
	OwnerDeclaration GoOwnerKind = "declaration"
)

type GoOwner struct {
	Path      string
	OwnerKind GoOwnerKind
	MatchKey  string
}

type GoOwnerMatch struct {
	TemplatePath    string
	DestinationPath string
}

type GoOwnerMatchResult struct {
	Matched              []GoOwnerMatch
	UnmatchedTemplate    []string
	UnmatchedDestination []string
}

type moduleImport struct {
	Path     string
	MatchKey string
	Text     string
}

type GoModuleImport = moduleImport

type moduleDeclaration struct {
	Path     string
	MatchKey string
	Text     string
}

type GoModuleDeclaration = moduleDeclaration

type GoAnalysis struct {
	Dialect      GoDialect
	Source       string
	Owners       []GoOwner
	Imports      []moduleImport
	Declarations []moduleDeclaration
}

func (GoAnalysis) Kind() string {
	return "go"
}

type GoFeatureProfile struct {
	Family            string
	SupportedDialects []GoDialect
	SupportedPolicies []astmerge.PolicyReference
}

type GoBackendFeatureProfile struct {
	Backend           string
	BackendRef        *treehaver.BackendReference
	SupportsDialects  bool
	SupportedPolicies []astmerge.PolicyReference
}

func destinationPreferredArrayPolicy() astmerge.PolicyReference {
	return astmerge.PolicyReference{Surface: astmerge.PolicySurfaceArray, Name: "destination_preferred_array"}
}

func GoFeatureProfileInfo() GoFeatureProfile {
	return GoFeatureProfile{
		Family:            "go",
		SupportedDialects: []GoDialect{DialectGo},
		SupportedPolicies: []astmerge.PolicyReference{destinationPreferredArrayPolicy()},
	}
}

func GoBackendFeatureProfileInfo(backend GoBackend) GoBackendFeatureProfile {
	resolved := resolveBackend(backend)
	if resolved != BackendTreeSitter {
		return GoBackendFeatureProfile{
			Backend:           string(resolved),
			BackendRef:        nil,
			SupportsDialects:  false,
			SupportedPolicies: []astmerge.PolicyReference{destinationPreferredArrayPolicy()},
		}
	}

	return GoBackendFeatureProfile{
		Backend:           treehaver.KreuzbergLanguagePackBackend.ID,
		BackendRef:        &treehaver.KreuzbergLanguagePackBackend,
		SupportsDialects:  true,
		SupportedPolicies: []astmerge.PolicyReference{destinationPreferredArrayPolicy()},
	}
}

func GoPlanContext(backend GoBackend) astmerge.ConformanceFamilyPlanContext {
	backendProfile := GoBackendFeatureProfileInfo(backend)
	return astmerge.ConformanceFamilyPlanContext{
		FamilyProfile: astmerge.FamilyFeatureProfile{
			Family:            GoFeatureProfileInfo().Family,
			SupportedDialects: []string{string(DialectGo)},
			SupportedPolicies: GoFeatureProfileInfo().SupportedPolicies,
		},
		FeatureProfile: &astmerge.ConformanceFeatureProfileView{
			Backend:           backendProfile.Backend,
			SupportsDialects:  backendProfile.SupportsDialects,
			SupportedPolicies: backendProfile.SupportedPolicies,
		},
	}
}

func GoBackends() []GoBackend {
	return []GoBackend{BackendTreeSitter}
}

func resolveBackend(backend GoBackend) GoBackend {
	if backend == "" {
		return BackendTreeSitter
	}
	return backend
}

func parseRequest(source string) treehaver.ParserRequest {
	return treehaver.ParserRequest{Source: source, Language: "go", Dialect: "go"}
}

func processRequest(source string) treehaver.ProcessRequest {
	return treehaver.ProcessRequest{Source: source, Language: "go"}
}

func lineAnchoredSpan(source string, span treehaver.ProcessSpan) string {
	lineStart := strings.LastIndex(source[:span.StartByte], "\n")
	if lineStart >= 0 {
		lineStart++
	} else {
		lineStart = 0
	}
	return strings.TrimSpace(source[lineStart:span.EndByte])
}

// importStatementText returns the whole import line that holds span.
// Core reports only the import spec (for example `"fmt"`), so the line is
// recovered from the source. A spec inside an `import ( ... )` group gets an
// `import ` prefix so the text stands alone as a statement.
func importStatementText(source string, span treehaver.ProcessSpan) string {
	start := strings.LastIndex(source[:span.StartByte], "\n") + 1
	end := len(source)
	if offset := strings.Index(source[span.EndByte:], "\n"); offset >= 0 {
		end = span.EndByte + offset
	}
	line := strings.TrimSpace(source[start:end])
	if strings.HasPrefix(line, "import ") || strings.HasPrefix(line, "import\t") {
		return line
	}
	return "import " + strings.TrimSpace(source[span.StartByte:span.EndByte])
}

func ParseGo(source string, _dialect GoDialect) astmerge.ParseResult[GoAnalysis] {
	return ParseGoWithBackend(source, DialectGo, BackendTreeSitter)
}

func ParseGoWithBackend(source string, _dialect GoDialect, backend GoBackend) astmerge.ParseResult[GoAnalysis] {
	resolved := resolveBackend(backend)
	if resolved != BackendTreeSitter {
		return astmerge.ParseResult[GoAnalysis]{
			OK: false,
			Diagnostics: []astmerge.Diagnostic{
				{
					Severity: astmerge.SeverityError,
					Category: astmerge.CategoryUnsupportedFeature,
					Message:  fmt.Sprintf("Unsupported Go backend %s.", resolved),
				},
			},
		}
	}

	parsed := treehaver.ParseWithLanguagePack(parseRequest(source))
	if !parsed.OK {
		return astmerge.ParseResult[GoAnalysis]{OK: false, Diagnostics: astmerge.DiagnosticsFromTreeHaver(parsed.Diagnostics)}
	}

	processed := treehaver.ProcessWithLanguagePack(processRequest(source))
	if !processed.OK || processed.Analysis == nil {
		return astmerge.ParseResult[GoAnalysis]{OK: false, Diagnostics: astmerge.DiagnosticsFromTreeHaver(processed.Diagnostics)}
	}
	if diagnostics := treehaver.StructuredImportSourceDiagnostics("go", processed.Analysis.Imports); len(diagnostics) > 0 {
		return astmerge.ParseResult[GoAnalysis]{OK: false, Diagnostics: astmerge.DiagnosticsFromTreeHaver(diagnostics)}
	}

	dedupedImports := make(map[string]moduleImport)
	importOrder := make([]string, 0)
	for _, item := range processed.Analysis.Imports {
		matchKey := item.Source
		candidate := moduleImport{
			Path:     "",
			MatchKey: matchKey,
			Text:     importStatementText(source, item.Span) + "\n",
		}
		current, ok := dedupedImports[matchKey]
		if !ok {
			importOrder = append(importOrder, matchKey)
			dedupedImports[matchKey] = candidate
			continue
		}
		if len(candidate.Text) > len(current.Text) {
			dedupedImports[matchKey] = candidate
		}
	}
	imports := make([]moduleImport, 0, len(importOrder))
	for index, matchKey := range importOrder {
		item := dedupedImports[matchKey]
		item.Path = "/imports/" + strconv.Itoa(index)
		imports = append(imports, item)
	}

	declarations := make([]moduleDeclaration, 0)
	for _, item := range processed.Analysis.Structure {
		if item.Name == "" {
			continue
		}
		declarations = append(declarations, moduleDeclaration{
			Path:     "/declarations/" + item.Name,
			MatchKey: item.Name,
			Text:     lineAnchoredSpan(source, item.Span) + "\n",
		})
	}
	slices.SortFunc(declarations, func(left, right moduleDeclaration) int {
		return strings.Compare(left.Path, right.Path)
	})

	owners := make([]GoOwner, 0, len(imports)+len(declarations))
	for _, item := range imports {
		owners = append(owners, GoOwner{Path: item.Path, OwnerKind: OwnerImport, MatchKey: item.MatchKey})
	}
	for _, item := range declarations {
		owners = append(owners, GoOwner{Path: item.Path, OwnerKind: OwnerDeclaration, MatchKey: item.MatchKey})
	}

	analysis := GoAnalysis{
		Dialect:      DialectGo,
		Source:       source,
		Owners:       owners,
		Imports:      imports,
		Declarations: declarations,
	}
	return astmerge.ParseResult[GoAnalysis]{OK: true, Diagnostics: []astmerge.Diagnostic{}, Analysis: &analysis}
}

func MatchGoOwners(template GoAnalysis, destination GoAnalysis) GoOwnerMatchResult {
	destinationOwners := make(map[string]struct{}, len(destination.Owners))
	for _, owner := range destination.Owners {
		destinationOwners[owner.Path] = struct{}{}
	}
	templateOwners := make(map[string]struct{}, len(template.Owners))
	for _, owner := range template.Owners {
		templateOwners[owner.Path] = struct{}{}
	}

	matched := make([]GoOwnerMatch, 0)
	unmatchedTemplate := make([]string, 0)
	for _, owner := range template.Owners {
		if _, ok := destinationOwners[owner.Path]; ok {
			matched = append(matched, GoOwnerMatch{TemplatePath: owner.Path, DestinationPath: owner.Path})
		} else {
			unmatchedTemplate = append(unmatchedTemplate, owner.Path)
		}
	}
	unmatchedDestination := make([]string, 0)
	for _, owner := range destination.Owners {
		if _, ok := templateOwners[owner.Path]; !ok {
			unmatchedDestination = append(unmatchedDestination, owner.Path)
		}
	}

	return GoOwnerMatchResult{Matched: matched, UnmatchedTemplate: unmatchedTemplate, UnmatchedDestination: unmatchedDestination}
}

func MergeGo(templateSource, destinationSource string, dialect GoDialect) astmerge.MergeResult[string] {
	return MergeGoWithBackend(templateSource, destinationSource, dialect, BackendTreeSitter)
}

func MergeGoWithBackend(templateSource, destinationSource string, dialect GoDialect, backend GoBackend) astmerge.MergeResult[string] {
	result := corebridge.MergeGoTemplate(templateSource, destinationSource, string(dialect), string(resolveBackend(backend)))
	if result.OK {
		result.Policies = []astmerge.PolicyReference{destinationPreferredArrayPolicy()}
	}
	return result
}
