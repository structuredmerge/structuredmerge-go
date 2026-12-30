// Package corebridge executes typed StructuredMerge core operations through
// the generated core binding and projects the results onto astmerge types.
// It is the Go counterpart of Ruby's Ast::Merge::TypedCoreProvider: family
// packages choose an explicit core provider and profile; no merge logic lives
// here.
package corebridge

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/core"
)

// Profile names one core provider profile.
type Profile struct {
	ProviderID string
	ProfileID  string
	Family     string
}

// Request is one typed operation. Sources are keyed by core role
// (source; incoming/current; base/ours/theirs).
type Request struct {
	Profile        Profile
	Dialect        string
	ParserLanguage string
	// ParserBackend names an already registered core parser (for example a
	// hosted Go parser). When empty, the language-pack parser for
	// ParserLanguage is used.
	ParserBackend string
	Policy        core.OperationPolicy
	Sources       map[core.SourceRole]string
}

var (
	parserMu sync.Mutex
	parsers  = map[string]string{}
)

func parserID(language string) (string, error) {
	parserMu.Lock()
	defer parserMu.Unlock()
	if id, ok := parsers[language]; ok {
		return id, nil
	}
	descriptor, err := core.RegisterLanguagePackParser("structuredmerge-go.tslp."+language, language)
	if err != nil {
		return "", err
	}
	parsers[language] = descriptor.ID
	return descriptor.ID, nil
}

// Merge2Policy is core's current-preferred template-into-current policy.
func Merge2Policy() core.OperationPolicy {
	return Merge2PolicyWithOptions(astmerge.MergeOptions{})
}

// Merge2PolicyWithOptions builds a directional merge2 policy from caller options.
func Merge2PolicyWithOptions(options astmerge.MergeOptions) core.OperationPolicy {
	policy := core.DirectionalMergePolicy{
		DirectionalMerge: "template-into-current",
		RenderPolicy:     "source-preserving",
	}
	if options.Preference != "" {
		policy.Preference = core.Ptr(string(options.Preference))
	}
	if options.AddTemplateOnlyNodes != nil {
		policy.AddTemplateOnlyNodes = core.Ptr(*options.AddTemplateOnlyNodes)
	}
	return core.NewOperationPolicyMerge2(policy)
}

// AnalyzePolicy requests a default analysis.
func AnalyzePolicy() core.OperationPolicy {
	return core.NewOperationPolicyAnalyze(core.AnalyzePolicy{})
}

// Execute runs request through core.ExecuteOperation.
func Execute(request Request) (*core.OperationResult, error) {
	parser := request.ParserBackend
	if parser == "" {
		var err error
		if parser, err = parserID(request.ParserLanguage); err != nil {
			return nil, fmt.Errorf("register %s parser: %w", request.ParserLanguage, err)
		}
	}
	sources := make(map[core.SourceRole]core.OperationSource, len(request.Sources))
	for role, text := range request.Sources {
		sum := sha256.Sum256([]byte(text))
		sources[role] = core.OperationSource{SourceID: string(role), Role: role, Content: core.Ptr(text),
			Encoding: "utf-8", ByteLength: uint64(len(text)), Sha256: hex.EncodeToString(sum[:])}
	}
	dialect := core.Ptr(request.Dialect)
	if request.Profile.Family == "python" {
		// The profile declares no explicit dialect.
		dialect = nil
	}
	return core.ExecuteOperation(core.OperationRequest{
		Schema:    "structuredmerge.operation-request/v1",
		RequestID: "go-" + request.Profile.ProviderID,
		Operation: request.Policy,
		Sources:   sources,
		ProviderSelection: &core.MergeProviderSelection{
			ProviderID: core.Ptr(request.Profile.ProviderID), Family: core.Ptr(request.Profile.Family),
			Dialect: dialect, ProfileID: core.Ptr(request.Profile.ProfileID),
			RequiredCapabilities: []string{request.Policy.Operation}},
		ParserSelection: &core.OperationParserSelection{Backend: core.Ptr(parser)},
	}, defaultLimits)
}

// defaultLimits bounds every core call made through this package.
var defaultLimits = core.ParseLimits{MaxBatchItems: 3, MaxInputBytes: 64 << 20, MaxNodes: 1_000_000, MaxDiagnostics: 1000}

// Diagnostics projects core diagnostics. A parse rejection of the current
// (destination) source is astmerge's destination_parse_error.
func Diagnostics(result *core.OperationResult) []astmerge.Diagnostic {
	diagnostics := make([]astmerge.Diagnostic, 0, len(result.Diagnostics))
	for _, record := range result.Diagnostics {
		var severity, category, message string
		var role core.SourceRole
		switch {
		case record.Canonical != nil:
			severity, category, message = string(record.Canonical.Severity), string(record.Canonical.Category), record.Canonical.Message
			if refs := record.Canonical.SourceRefs; len(refs) == 1 {
				role = refs[0].Role
			}
		case record.Migration != nil:
			severity, category, message = record.Migration.Severity, record.Migration.Category, record.Migration.Message
			if record.Migration.SourceRole != nil {
				role = *record.Migration.SourceRole
			}
		default:
			continue
		}
		projected := astmerge.DiagnosticCategory(category)
		if projected == astmerge.CategoryParseError && role == core.SourceRoleCurrent {
			projected = astmerge.CategoryDestinationParseError
		}
		diagnostics = append(diagnostics, astmerge.Diagnostic{
			Severity: astmerge.DiagnosticSeverity(severity), Category: projected, Message: message})
	}
	return diagnostics
}

// Failure is a failed result carrying one provider diagnostic.
func Failure(err error) []astmerge.Diagnostic {
	return []astmerge.Diagnostic{{Severity: astmerge.SeverityError, Category: astmerge.CategoryUnsupportedFeature,
		Message: "structuredmerge core: " + err.Error()}}
}

// Owner is the portable subset of a core analysis owner record.
type Owner struct {
	Path     string  `json:"path"`
	Kind     string  `json:"kind"`
	MatchKey *string `json:"match_key"`
	Span     struct {
		Range struct {
			StartByte int `json:"start_byte"`
			EndByte   int `json:"end_byte"`
		} `json:"range"`
	} `json:"span"`
}

// Owners decodes analysis.owners.
func Owners(result *core.OperationResult) ([]Owner, error) {
	if result.Analysis == nil {
		return nil, fmt.Errorf("core result has no analysis")
	}
	var owners []Owner
	if err := json.Unmarshal(result.Analysis.Extra["owners"], &owners); err != nil {
		return nil, fmt.Errorf("decode core owners: %w", err)
	}
	return owners, nil
}

// ProfileDialects lists a core profile's explicit dialects from the catalog.
func ProfileDialects(profileID string) []string {
	catalog := core.GetOperationProfileCatalog()
	if catalog == nil {
		return nil
	}
	for _, profile := range catalog.Profiles {
		if profile.ID == profileID {
			return append([]string(nil), profile.ExplicitDialects...)
		}
	}
	return nil
}
