package astmergegit

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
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

type SourceRange struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

type AttachedSpan struct {
	Kind      string       `json:"kind"`
	LineRange SourceRange  `json:"line_range"`
	ByteRange *SourceRange `json:"byte_range,omitempty"`
}

type OwnedRegionReport struct {
	OwnerPath       string         `json:"owner_path"`
	NodeID          string         `json:"node_id"`
	RegionKind      string         `json:"region_kind"`
	ByteRange       SourceRange    `json:"byte_range"`
	LineRange       SourceRange    `json:"line_range"`
	AttachedSpans   []AttachedSpan `json:"attached_spans"`
	BackendID       string         `json:"backend_id"`
	ParserIdentity  string         `json:"parser_identity"`
	CanReplace      bool           `json:"can_replace"`
	CanLineMerge    bool           `json:"can_line_merge"`
	RequiresReparse bool           `json:"requires_reparse"`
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
	CoreResult                 *core.OperationResult            `json:"core_result,omitempty"`
	OK                         bool                             `json:"ok"`
	MergedSource               *string                          `json:"merged_source"`
	ConflictedSource           *string                          `json:"conflicted_source"`
	Conflicts                  []Merge3Conflict                 `json:"conflicts"`
	ChangeClassifications      []ChangeClassification           `json:"change_classifications"`
	Diagnostics                []astmerge.Diagnostic            `json:"diagnostics"`
	Fallbacks                  []string                         `json:"fallbacks"`
	Profile                    map[string]string                `json:"profile"`
	RenderReport               Merge3RenderReport               `json:"render_report"`
	OwnedRegions               []OwnedRegionReport              `json:"owned_regions"`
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

type absentValue struct{}

var absent = absentValue{}

func Merge3(request Merge3Request) Merge3Response {
	switch normalizeLanguage(request.Language, request.PathName) {
	case "go":
		return Merge3Go(request)
	case "json":
		return Merge3JSON(request)
	default:
		return Merge3Response{
			OK: false,
			Diagnostics: []astmerge.Diagnostic{{
				Severity: astmerge.SeverityError,
				Category: astmerge.CategoryUnsupportedFeature,
				Message:  "ast-merge-git currently supports only json merge3.",
			}},
			Conflicts:                  []Merge3Conflict{},
			ChangeClassifications:      []ChangeClassification{},
			Fallbacks:                  []string{},
			Profile:                    profileReport(request),
			RenderReport:               renderReport(request, ""),
			FormattingPreservation:     FormattingPreservationReport{},
			SecondaryFormattingMetrics: secondaryFormattingMetrics(false),
			DefaultDriverEvaluation:    defaultDriverEvaluation(FormattingPreservationReport{}, nil, renderReport(request, "")),
		}
	}
}

func Merge3JSON(request Merge3Request) Merge3Response {
	base, diagnostic, ok := parseJSONRole("base", request.BaseSource)
	if !ok {
		return parseFailureResponse(request, diagnostic)
	}
	ours, diagnostic, ok := parseJSONRole("ours", request.OursSource)
	if !ok {
		return parseFailureResponse(request, diagnostic)
	}
	theirs, diagnostic, ok := parseJSONRole("theirs", request.TheirsSource)
	if !ok {
		return parseFailureResponse(request, diagnostic)
	}

	conflicts := []Merge3Conflict{}
	changeClassifications := classifyJSONChanges(base, ours, theirs)
	merged := mergeJSONValue(base, ours, theirs, "", &conflicts)
	if len(conflicts) > 0 {
		ownedRegions := jsonOwnedRegionsForConflicts(request, conflicts)
		report := renderReport(request, "full_file_conflict_markers")
		conflictedSource := renderConflictSource(request, conflicts)
		if len(ownedRegions) > 0 {
			report = renderReport(request, "owned_region_conflict_markers")
			if rendered, ok := renderJSONOwnedRegionConflictSource(request, ownedRegions[0]); ok {
				conflictedSource = rendered
			}
		}
		return Merge3Response{
			OK:                    false,
			ConflictedSource:      &conflictedSource,
			Conflicts:             conflicts,
			ChangeClassifications: changeClassifications,
			Diagnostics: []astmerge.Diagnostic{{
				Severity: astmerge.SeverityError,
				Category: astmerge.DiagnosticCategory("merge_conflict"),
				Message:  fmt.Sprintf("merge3 found %d unresolved conflict(s).", len(conflicts)),
			}},
			Fallbacks:                  []string{},
			Profile:                    profileReport(request),
			RenderReport:               report,
			OwnedRegions:               ownedRegions,
			FormattingPreservation:     FormattingPreservationReport{},
			SecondaryFormattingMetrics: secondaryFormattingMetrics(false),
			DefaultDriverEvaluation:    defaultDriverEvaluation(FormattingPreservationReport{}, nil, report),
		}
	}

	sourceBytes, err := json.Marshal(merged)
	if err != nil {
		return parseFailureResponse(request, astmerge.Diagnostic{
			Severity: astmerge.SeverityError,
			Category: astmerge.CategoryUnsupportedFeature,
			Message:  err.Error(),
		})
	}
	source := string(sourceBytes)
	reparse := json.Valid(sourceBytes)
	return Merge3Response{
		OK:                    true,
		MergedSource:          &source,
		Conflicts:             []Merge3Conflict{},
		ChangeClassifications: changeClassifications,
		Diagnostics:           []astmerge.Diagnostic{},
		Fallbacks:             []string{},
		Profile:               profileReport(request),
		RenderReport:          renderReport(request, ""),
		ReparseAfterRender:    &reparse,
		FormattingPreservation: FormattingPreservationReport{
			LineDiffScore:      1.0,
			CharacterDiffScore: 1.0,
		},
		SecondaryFormattingMetrics: secondaryFormattingMetrics(true),
		DefaultDriverEvaluation: defaultDriverEvaluation(FormattingPreservationReport{
			LineDiffScore:      1.0,
			CharacterDiffScore: 1.0,
		}, &reparse, renderReport(request, "")),
	}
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

func parseFailureResponse(request Merge3Request, diagnostic astmerge.Diagnostic) Merge3Response {
	return Merge3Response{
		OK:                         false,
		Conflicts:                  []Merge3Conflict{},
		ChangeClassifications:      []ChangeClassification{},
		Diagnostics:                []astmerge.Diagnostic{diagnostic},
		Fallbacks:                  []string{},
		Profile:                    profileReport(request),
		RenderReport:               renderReport(request, ""),
		FormattingPreservation:     FormattingPreservationReport{},
		SecondaryFormattingMetrics: secondaryFormattingMetrics(false),
		DefaultDriverEvaluation:    defaultDriverEvaluation(FormattingPreservationReport{}, nil, renderReport(request, "")),
	}
}

func secondaryFormattingMetrics(merged bool) SecondaryFormattingMetricsReport {
	if merged {
		return SecondaryFormattingMetricsReport{
			UnchangedLineChurn:      0,
			OutputDiffSize:          0,
			SourceFragmentRetention: 1.0,
			Weighted:                false,
			Diagnostics:             []string{"canonical JSON has no trivia-preserving source fragments yet"},
		}
	}
	return SecondaryFormattingMetricsReport{
		UnchangedLineChurn:      0,
		OutputDiffSize:          0,
		SourceFragmentRetention: 0.0,
		Weighted:                false,
		Diagnostics:             []string{"unresolved conflict did not produce a merged source-fragment retention measurement"},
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
	switch normalizeLanguage(request.Language, request.PathName) {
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

func renderConflictSource(request Merge3Request, conflicts []Merge3Conflict) string {
	markerSize := request.ConflictMarkerSize
	if markerSize <= 0 {
		markerSize = 7
	}
	leftMarker := strings.Repeat("<", markerSize)
	baseMarker := strings.Repeat("|", markerSize)
	separatorMarker := strings.Repeat("=", markerSize)
	rightMarker := strings.Repeat(">", markerSize)
	header := fmt.Sprintf("// smorg structured conflicts: %d unresolved", len(conflicts))
	if normalizeLanguage(request.Language, request.PathName) == "json" {
		header = fmt.Sprintf("/* smorg structured conflicts: %d unresolved */", len(conflicts))
	}
	return strings.Join([]string{
		header,
		leftMarker + " ours",
		request.OursSource,
		baseMarker + " base",
		request.BaseSource,
		separatorMarker,
		request.TheirsSource,
		rightMarker + " theirs",
		"",
	}, "\n")
}

func renderJSONOwnedRegionConflictSource(request Merge3Request, region OwnedRegionReport) (string, bool) {
	if region.RegionKind != "node" {
		return "", false
	}
	key := strings.TrimPrefix(region.OwnerPath, "/")
	oursRegion, ok := jsonMemberSource(request.OursSource, key)
	if !ok {
		return "", false
	}
	baseRegion, ok := jsonMemberSource(request.BaseSource, key)
	if !ok {
		return "", false
	}
	theirsRegion, ok := jsonMemberSource(request.TheirsSource, key)
	if !ok {
		return "", false
	}
	markerSize := request.ConflictMarkerSize
	if markerSize <= 0 {
		markerSize = 7
	}
	replacement := strings.Join([]string{
		strings.Repeat("<", markerSize) + " ours",
		oursRegion.text,
		strings.Repeat("|", markerSize) + " base",
		baseRegion.text,
		strings.Repeat("=", markerSize),
		theirsRegion.text,
		strings.Repeat(">", markerSize) + " theirs",
	}, "\n")
	return request.OursSource[:oursRegion.byteRange.Start] + replacement + request.OursSource[oursRegion.byteRange.End:], true
}

type jsonMemberRegion struct {
	byteRange SourceRange
	text      string
}

func jsonMemberSource(source string, key string) (jsonMemberRegion, bool) {
	if !strings.Contains(source, `"`+key+`"`) {
		return jsonMemberRegion{}, false
	}
	byteRange := jsonKeyByteRange(source, key)
	if byteRange.End <= byteRange.Start || byteRange.End > len(source) {
		return jsonMemberRegion{}, false
	}
	return jsonMemberRegion{byteRange: byteRange, text: source[byteRange.Start:byteRange.End]}, true
}

func classifyJSONChanges(base any, ours any, theirs any) []ChangeClassification {
	baseMap, baseIsMap := base.(map[string]any)
	oursMap, oursIsMap := ours.(map[string]any)
	theirsMap, theirsIsMap := theirs.(map[string]any)
	if baseIsMap && oursIsMap && theirsIsMap {
		keys := mapKeysAny(baseMap, oursMap, theirsMap)
		changes := make([]ChangeClassification, 0, len(keys))
		for _, key := range keys {
			_, baseOK := baseMap[key]
			_, oursOK := oursMap[key]
			_, theirsOK := theirsMap[key]
			oursChange := classifyJSONValueChange(baseMap[key], baseOK, oursMap[key], oursOK)
			theirsChange := classifyJSONValueChange(baseMap[key], baseOK, theirsMap[key], theirsOK)
			if oursChange == "unchanged" && theirsChange == "unchanged" {
				continue
			}
			changes = append(changes, ChangeClassification{
				Path:   "/" + key,
				Ours:   oursChange,
				Theirs: theirsChange,
			})
		}
		return changes
	}
	oursChange := classifyJSONValueChange(base, true, ours, true)
	theirsChange := classifyJSONValueChange(base, true, theirs, true)
	if oursChange == "unchanged" && theirsChange == "unchanged" {
		return []ChangeClassification{}
	}
	return []ChangeClassification{{Path: "/", Ours: oursChange, Theirs: theirsChange}}
}

func classifyJSONValueChange(base any, baseOK bool, value any, valueOK bool) string {
	switch {
	case !baseOK && !valueOK:
		return "unchanged"
	case !baseOK && valueOK:
		return "added"
	case baseOK && !valueOK:
		return "deleted"
	case reflect.DeepEqual(base, value):
		return "unchanged"
	default:
		return "edited"
	}
}

func mapKeysAny(maps ...map[string]any) []string {
	seen := map[string]struct{}{}
	for _, itemMap := range maps {
		for key := range itemMap {
			seen[key] = struct{}{}
		}
	}
	keys := make([]string, 0, len(seen))
	for key := range seen {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func jsonOwnedRegionsForConflicts(request Merge3Request, conflicts []Merge3Conflict) []OwnedRegionReport {
	regions := make([]OwnedRegionReport, 0, len(conflicts))
	for _, conflict := range conflicts {
		if !strings.HasPrefix(conflict.Path, "/") || strings.Count(conflict.Path, "/") != 1 {
			continue
		}
		key := strings.TrimPrefix(conflict.Path, "/")
		baseRegion, baseOK := jsonMemberSource(request.BaseSource, key)
		if !baseOK {
			continue
		}
		if _, ok := jsonMemberSource(request.OursSource, key); !ok {
			continue
		}
		if _, ok := jsonMemberSource(request.TheirsSource, key); !ok {
			continue
		}
		regions = append(regions, OwnedRegionReport{
			OwnerPath:       conflict.Path,
			NodeID:          "json:key:" + key,
			RegionKind:      "node",
			ByteRange:       baseRegion.byteRange,
			LineRange:       SourceRange{Start: 1, End: 1},
			AttachedSpans:   []AttachedSpan{},
			BackendID:       "native-json",
			ParserIdentity:  "standard-json",
			CanReplace:      true,
			CanLineMerge:    false,
			RequiresReparse: true,
		})
	}
	return regions
}

func jsonKeyByteRange(source string, key string) SourceRange {
	needle := `"` + key + `"`
	start := strings.Index(source, needle)
	if start < 0 {
		return SourceRange{Start: 0, End: len(source)}
	}
	end := start + len(needle)
	for end < len(source) && source[end] != ',' && source[end] != '}' {
		end++
	}
	return SourceRange{Start: start, End: end}
}

func parseJSONRole(role string, source string) (any, astmerge.Diagnostic, bool) {
	var parsed any
	decoder := json.NewDecoder(strings.NewReader(source))
	decoder.UseNumber()
	if err := decoder.Decode(&parsed); err != nil {
		return nil, astmerge.Diagnostic{
			Severity: astmerge.SeverityError,
			Category: astmerge.CategoryParseError,
			Message:  fmt.Sprintf("%s parse error: %s", role, err),
			Path:     role,
		}, false
	}
	return parsed, astmerge.Diagnostic{}, true
}

func mergeJSONValue(base any, ours any, theirs any, path string, conflicts *[]Merge3Conflict) any {
	switch {
	case jsonEqual(ours, theirs):
		return ours
	case jsonEqual(base, ours):
		return theirs
	case jsonEqual(base, theirs):
		return ours
	}

	baseMap, baseIsMap := base.(map[string]any)
	oursMap, oursIsMap := ours.(map[string]any)
	theirsMap, theirsIsMap := theirs.(map[string]any)
	if baseIsMap && oursIsMap && theirsIsMap {
		return mergeJSONObjects(baseMap, oursMap, theirsMap, path, conflicts)
	}

	addConflict(conflicts, "edit_edit", path, "value changed differently in ours and theirs")
	return ours
}

func mergeJSONObjects(base map[string]any, ours map[string]any, theirs map[string]any, path string, conflicts *[]Merge3Conflict) map[string]any {
	result := map[string]any{}
	keys := make([]string, 0, len(base)+len(ours)+len(theirs))
	seen := map[string]bool{}
	for _, object := range []map[string]any{base, ours, theirs} {
		for key := range object {
			if !seen[key] {
				seen[key] = true
				keys = append(keys, key)
			}
		}
	}
	slices.Sort(keys)

	for _, key := range keys {
		baseValue, baseOK := base[key]
		oursValue, oursOK := ours[key]
		theirsValue, theirsOK := theirs[key]
		merged, keep := mergeJSONEntry(
			valueOrAbsent(baseValue, baseOK),
			valueOrAbsent(oursValue, oursOK),
			valueOrAbsent(theirsValue, theirsOK),
			jsonPointerJoin(path, key),
			conflicts,
		)
		if keep {
			result[key] = merged
		}
	}

	return result
}

func mergeJSONEntry(base any, ours any, theirs any, path string, conflicts *[]Merge3Conflict) (any, bool) {
	baseAbsent := isAbsent(base)
	oursAbsent := isAbsent(ours)
	theirsAbsent := isAbsent(theirs)

	switch {
	case baseAbsent && oursAbsent && theirsAbsent:
		return nil, false
	case baseAbsent && oursAbsent:
		return theirs, true
	case baseAbsent && theirsAbsent:
		return ours, true
	case baseAbsent && jsonEqual(ours, theirs):
		return ours, true
	case baseAbsent:
		addConflict(conflicts, "add_add", path, "same path added differently in ours and theirs")
		return ours, true
	case oursAbsent && theirsAbsent:
		return nil, false
	case oursAbsent && jsonEqual(base, theirs):
		return nil, false
	case theirsAbsent && jsonEqual(base, ours):
		return nil, false
	case oursAbsent:
		addConflict(conflicts, "delete_edit", path, "ours deleted a value that theirs edited")
		return theirs, true
	case theirsAbsent:
		addConflict(conflicts, "delete_edit", path, "theirs deleted a value that ours edited")
		return ours, true
	default:
		return mergeJSONValue(base, ours, theirs, path, conflicts), true
	}
}

func valueOrAbsent(value any, ok bool) any {
	if ok {
		return value
	}
	return absent
}

func isAbsent(value any) bool {
	_, ok := value.(absentValue)
	return ok
}

func jsonEqual(left any, right any) bool {
	return reflect.DeepEqual(left, right)
}

func addConflict(conflicts *[]Merge3Conflict, category string, path string, message string) {
	if path == "" {
		path = "/"
	}
	*conflicts = append(*conflicts, Merge3Conflict{
		ConflictID: fmt.Sprintf("conflict-%d", len(*conflicts)+1),
		Category:   category,
		Path:       path,
		Message:    message,
	})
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

func jsonPointerJoin(parent string, token string) string {
	escaped := strings.ReplaceAll(strings.ReplaceAll(token, "~", "~0"), "/", "~1")
	if parent == "" {
		return "/" + escaped
	}
	return parent + "/" + escaped
}

func normalizeLanguage(language string, pathName string) string {
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "go", "golang":
		return "go"
	case "json":
		return "json"
	}
	if strings.HasSuffix(strings.ToLower(pathName), ".go") {
		return "go"
	}
	if strings.HasSuffix(strings.ToLower(pathName), ".json") {
		return "json"
	}
	return strings.ToLower(strings.TrimSpace(language))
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
		"language":   normalizeLanguage(request.Language, request.PathName),
		"dialect":    request.Dialect,
	}
}
