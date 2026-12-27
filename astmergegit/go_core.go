package astmergegit

import (
	"fmt"
	"strings"

	"github.com/structuredmerge/structuredmerge-go/core"
	"github.com/structuredmerge/structuredmerge-go/gomerge"
	"github.com/structuredmerge/structuredmerge-go/internal/corebridge"
)

// Merge3Go merges a Go file using the language-pack parser and the kernel walk.
func Merge3Go(request Merge3Request) Merge3Response {
	return Merge3GoWithBackend(request, gomerge.BackendTreeSitter)
}

// Merge3GoWithBackend selects a Go parser while keeping the same kernel walk.
func Merge3GoWithBackend(request Merge3Request, backend gomerge.GoBackend) Merge3Response {
	parser, err := corebridge.GoParserBackend(string(backend))
	if err != nil {
		return coreGoFailure(request, err)
	}
	if request.RenderPolicy != "" && request.RenderPolicy != "canonical" && request.RenderPolicy != "source-preserving" {
		return coreGoFailure(request, fmt.Errorf("unsupported Go render policy %q", request.RenderPolicy))
	}
	if request.ConflictMarkerSize != 0 && request.ConflictMarkerSize != 7 {
		return coreGoFailure(request, fmt.Errorf("unsupported custom Go conflict marker size %d", request.ConflictMarkerSize))
	}
	switch request.FallbackPolicy {
	case "", "none", "line", "local", "full-file":
	default:
		return coreGoFailure(request, fmt.Errorf("unsupported Go fallback policy %q", request.FallbackPolicy))
	}

	result, err := corebridge.Execute(corebridge.Request{
		Profile: corebridge.Profile{ProviderID: "kernel.go", ProfileID: "kernel.go.owners.v1", Family: "go"},
		Dialect: "go", ParserBackend: parser,
		Policy: core.NewOperationPolicyMerge3(core.ThreeWayMergePolicy{RenderPolicy: "source-preserving"}),
		Sources: map[core.SourceRole]string{
			core.SourceRoleBase: request.BaseSource, core.SourceRoleOurs: request.OursSource,
			core.SourceRoleTheirs: request.TheirsSource,
		},
	})
	if err != nil {
		return coreGoFailure(request, err)
	}
	report := renderReportWithBackend(request, "core_walk", string(backend), parser)
	response := Merge3Response{
		OK: result.Ok, MergedSource: result.Output, ConflictedSource: result.ConflictedOutput,
		Conflicts: []Merge3Conflict{}, ChangeClassifications: []ChangeClassification{},
		Diagnostics: corebridge.Diagnostics(result), Fallbacks: []string{}, Profile: profileReport(request),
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

func coreGoFailure(request Merge3Request, err error) Merge3Response {
	return parseFailureResponse(request, corebridge.Failure(err)[0])
}
