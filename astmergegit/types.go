package astmergegit

import (
	"strings"

	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/core"
)

type Merge3Request struct {
	BaseSource         string `json:"base_source"`
	OursSource         string `json:"ours_source"`
	TheirsSource       string `json:"theirs_source"`
	PathName           string `json:"path_name,omitempty"`
	Language           string `json:"language,omitempty"`
	Dialect            string `json:"dialect,omitempty"`
	ProfileID          string `json:"profile_id,omitempty"`
	FallbackPolicy     string `json:"fallback_policy,omitempty"`
	ConflictMarkerSize int    `json:"conflict_marker_size,omitempty"`
	RenderPolicy       string `json:"render_policy,omitempty"`
}

type Merge3Conflict struct {
	ConflictID string `json:"conflict_id"`
	Category   string `json:"category"`
	Path       string `json:"path"`
	Message    string `json:"message"`
}

type ChangeClassification struct {
	Path   string `json:"path"`
	Ours   string `json:"ours"`
	Theirs string `json:"theirs"`
}

type Merge3RenderReport struct {
	Strategy       string `json:"strategy"`
	BackendID      string `json:"backend_id,omitempty"`
	ParserIdentity string `json:"parser_identity,omitempty"`
}

type FormattingPreservationReport struct {
	LineDiffScore      float64 `json:"line_diff_score"`
	CharacterDiffScore float64 `json:"character_diff_score"`
}

type SecondaryFormattingMetricsReport struct {
	UnchangedLineChurn      int      `json:"unchanged_line_churn"`
	OutputDiffSize          int      `json:"output_diff_size"`
	SourceFragmentRetention float64  `json:"source_fragment_retention"`
	Weighted                bool     `json:"weighted"`
	Diagnostics             []string `json:"diagnostics"`
}

type DefaultDriverEvaluation struct {
	Status              string     `json:"status"`
	FormattingThreshold float64    `json:"formatting_threshold"`
	FormattingScore     float64    `json:"formatting_score"`
	HardGates           []HardGate `json:"hard_gates"`
	BlockingReasons     []string   `json:"blocking_reasons"`
	Diagnostics         []string   `json:"diagnostics"`
}

type HardGate struct {
	Name     string `json:"name"`
	Passed   bool   `json:"passed"`
	Weighted bool   `json:"weighted"`
}

type Merge3Response struct {
	CoreResult       *core.OperationResult `json:"core_result,omitempty"`
	OK               bool                  `json:"ok"`
	MergedSource     *string               `json:"merged_source"`
	ConflictedSource *string               `json:"conflicted_source"`
	Conflicts        []Merge3Conflict      `json:"conflicts"`
	// ChangeClassifications is part of the report contract. The kernel does
	// not classify changes, so the walk leaves it empty.
	ChangeClassifications      []ChangeClassification           `json:"change_classifications"`
	Diagnostics                []astmerge.Diagnostic            `json:"diagnostics"`
	Fallbacks                  []string                         `json:"fallbacks"`
	Profile                    map[string]string                `json:"profile"`
	RenderReport               Merge3RenderReport               `json:"render_report"`
	FormattingPreservation     FormattingPreservationReport     `json:"formatting_preservation"`
	SecondaryFormattingMetrics SecondaryFormattingMetricsReport `json:"secondary_formatting_metrics"`
	DefaultDriverEvaluation    DefaultDriverEvaluation          `json:"default_driver_evaluation"`
	ReparseAfterRender         *bool                            `json:"reparse_after_render"`
}

type CommentDeltaResult struct {
	OK            bool             `json:"ok"`
	MergedComment *string          `json:"merged_comment"`
	Conflicts     []Merge3Conflict `json:"conflicts"`
}

func MergeCommentDelta(baseComment *string, oursComment *string, theirsComment *string, ownerPath string) CommentDeltaResult {
	conflicts := []Merge3Conflict{}
	var mergedComment *string

	switch {
	case stringPointersEqual(oursComment, theirsComment):
		mergedComment = cloneStringPointer(oursComment)
	case stringPointersEqual(baseComment, oursComment):
		mergedComment = cloneStringPointer(theirsComment)
	case stringPointersEqual(baseComment, theirsComment):
		mergedComment = cloneStringPointer(oursComment)
	case oursComment == nil:
		conflicts = append(conflicts, commentConflict("delete_edit", ownerPath, "ours deleted a comment that theirs edited"))
	case theirsComment == nil:
		conflicts = append(conflicts, commentConflict("delete_edit", ownerPath, "theirs deleted a comment that ours edited"))
	default:
		conflicts = append(conflicts, commentConflict("edit_edit", ownerPath, "comment changed differently in ours and theirs"))
	}

	return CommentDeltaResult{
		OK:            len(conflicts) == 0,
		MergedComment: mergedComment,
		Conflicts:     conflicts,
	}
}

func failureResponse(request Merge3Request, diagnostics []astmerge.Diagnostic) Merge3Response {
	return Merge3Response{
		OK:                         false,
		Conflicts:                  []Merge3Conflict{},
		ChangeClassifications:      []ChangeClassification{},
		Diagnostics:                diagnostics,
		Fallbacks:                  []string{},
		Profile:                    profileReport(request),
		RenderReport:               renderReport(request, ""),
		FormattingPreservation:     FormattingPreservationReport{},
		SecondaryFormattingMetrics: secondaryFormattingMetricsForRetention(0),
		DefaultDriverEvaluation:    defaultDriverEvaluation(FormattingPreservationReport{}, nil, renderReport(request, "")),
	}
}

func secondaryFormattingMetricsForRetention(retention float64) SecondaryFormattingMetricsReport {
	return SecondaryFormattingMetricsReport{
		UnchangedLineChurn:      0,
		OutputDiffSize:          0,
		SourceFragmentRetention: retention,
		Weighted:                false,
		Diagnostics:             []string{"source-fragment retention measured by exact source-line reuse"},
	}
}

func sourceFragmentFormattingReport(request Merge3Request, output string) FormattingPreservationReport {
	sourceLines := retainedSourceLineSet(request.BaseSource, request.OursSource, request.TheirsSource)
	outputLines := nonEmptyLines(output)
	if len(outputLines) == 0 {
		return FormattingPreservationReport{LineDiffScore: 1.0, CharacterDiffScore: 1.0}
	}
	retainedLines := 0
	retainedChars := 0
	totalChars := 0
	for _, line := range outputLines {
		totalChars += len(line)
		if sourceLines[strings.TrimSpace(line)] {
			retainedLines++
			retainedChars += len(line)
		}
	}
	lineScore := float64(retainedLines) / float64(len(outputLines))
	characterScore := 1.0
	if totalChars > 0 {
		characterScore = float64(retainedChars) / float64(totalChars)
	}
	return FormattingPreservationReport{
		LineDiffScore:      lineScore,
		CharacterDiffScore: characterScore,
	}
}

func retainedSourceLineSet(sources ...string) map[string]bool {
	lines := map[string]bool{}
	for _, source := range sources {
		for _, line := range nonEmptyLines(source) {
			lines[strings.TrimSpace(line)] = true
		}
	}
	return lines
}

func nonEmptyLines(source string) []string {
	rawLines := strings.Split(source, "\n")
	lines := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

func defaultDriverEvaluation(formatting FormattingPreservationReport, reparse *bool, render Merge3RenderReport) DefaultDriverEvaluation {
	const threshold = 0.95
	score := (formatting.LineDiffScore + formatting.CharacterDiffScore) / 2
	reparsePassed := reparse != nil && *reparse
	noFullFileRewrite := render.Strategy != "full_file_conflict_markers"
	coherentConflictMarkers := render.Strategy != "full_file_conflict_markers"
	hardGates := []HardGate{
		{Name: "reparse_after_render", Passed: reparsePassed, Weighted: false},
		{Name: "no_full_file_rewrite", Passed: noFullFileRewrite, Weighted: false},
		{Name: "coherent_conflict_marker_placement", Passed: coherentConflictMarkers, Weighted: false},
	}
	blockingReasons := []string{}
	if !reparsePassed {
		blockingReasons = append(blockingReasons, "rendered output did not reparse")
	}
	if score < threshold {
		blockingReasons = append(blockingReasons, "formatting score is below threshold")
	}
	if !noFullFileRewrite {
		blockingReasons = append(blockingReasons, "full-file rewrite or conflict markers were used")
	}
	if !coherentConflictMarkers {
		blockingReasons = append(blockingReasons, "conflict marker placement is not syntactically coherent")
	}
	status := "recommended"
	if len(blockingReasons) > 0 {
		status = "not_recommended"
	}
	return DefaultDriverEvaluation{
		Status:              status,
		FormattingThreshold: threshold,
		FormattingScore:     score,
		HardGates:           hardGates,
		BlockingReasons:     blockingReasons,
		Diagnostics:         []string{"default-driver evaluation is advisory unless explicitly required"},
	}
}

func renderReport(request Merge3Request, strategy string) Merge3RenderReport {
	if strategy == "" {
		strategy = normalizedRenderPolicy(request.RenderPolicy)
	}
	report := Merge3RenderReport{Strategy: strategy}
	switch NormalizeLanguage(request.Language, request.PathName) {
	case "json":
		report.BackendID = "native-json"
		report.ParserIdentity = "standard-json"
	case "go":
		report.BackendID = "go-parser"
		report.ParserIdentity = "go/parser"
	}
	return report
}

func renderReportWithBackend(request Merge3Request, strategy string, backendID string, parserIdentity string) Merge3RenderReport {
	report := renderReport(request, strategy)
	if backendID != "" {
		report.BackendID = backendID
	}
	if parserIdentity != "" {
		report.ParserIdentity = parserIdentity
	}
	return report
}

func commentConflict(category string, path string, message string) Merge3Conflict {
	if path == "" {
		path = "/"
	}
	return Merge3Conflict{
		ConflictID: "comment-conflict-1",
		Category:   category,
		Path:       path,
		Message:    message,
	}
}

func stringPointersEqual(left *string, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func cloneStringPointer(value *string) *string {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}

func normalizedRenderPolicy(policy string) string {
	if strings.TrimSpace(policy) == "" {
		return "canonical"
	}
	return strings.TrimSpace(policy)
}

func profileReport(request Merge3Request) map[string]string {
	return map[string]string{
		"profile_id": request.ProfileID,
		"language":   NormalizeLanguage(request.Language, request.PathName),
		"dialect":    request.Dialect,
	}
}
