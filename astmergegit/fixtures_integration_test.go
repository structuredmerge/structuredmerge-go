package astmergegit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/structuredmerge/structuredmerge-go/gomerge"
)

func readFixture(t *testing.T, parts ...string) map[string]any {
	t.Helper()
	pathParts := append([]string{"..", "..", "fixtures"}, parts...)
	source, err := os.ReadFile(filepath.Join(pathParts...))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var fixture map[string]any
	if err := json.Unmarshal(source, &fixture); err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	return fixture
}

func decodeFixtureValue[T any](t *testing.T, raw any) T {
	t.Helper()
	source, err := json.Marshal(raw)
	if err != nil {
		t.Fatalf("marshal fixture value: %v", err)
	}
	var decoded T
	if err := json.Unmarshal(source, &decoded); err != nil {
		t.Fatalf("decode fixture value: %v", err)
	}
	return decoded
}

func TestGitMerge3ContractFixture(t *testing.T) {
	fixture := readFixture(t, "diagnostics", "slice-950-git-merge3-contract", "git-merge3-contract.json")
	contract := fixture["contract"].(map[string]any)
	if contract["package"] != "ast-merge-git" || contract["operation"] != "merge3" {
		t.Fatalf("unexpected contract metadata: %+v", contract)
	}

	cases := fixture["cases"].([]any)
	for _, rawCase := range cases {
		testCase := rawCase.(map[string]any)
		t.Run(testCase["case_id"].(string), func(t *testing.T) {
			request := decodeFixtureValue[Merge3Request](t, testCase["request"])
			expected := testCase["expected"].(map[string]any)

			result := Merge3(request)
			if result.OK != expected["ok"].(bool) {
				t.Fatalf("unexpected ok: got %v result=%+v", result.OK, result)
			}
			if len(result.Conflicts) != int(expected["conflict_count"].(float64)) {
				t.Fatalf("unexpected conflicts: %+v", result.Conflicts)
			}
			if rawClassifications, ok := expected["change_classifications"]; ok {
				expectedClassifications := decodeFixtureValue[[]ChangeClassification](t, rawClassifications)
				if !reflect.DeepEqual(result.ChangeClassifications, expectedClassifications) {
					t.Fatalf("unexpected change classifications: got=%+v expected=%+v", result.ChangeClassifications, expectedClassifications)
				}
			}
			if expected["reparse_after_render"] == nil {
				if result.ReparseAfterRender != nil {
					t.Fatalf("expected nil reparse result, got %+v", *result.ReparseAfterRender)
				}
			} else if result.ReparseAfterRender == nil || *result.ReparseAfterRender != expected["reparse_after_render"].(bool) {
				t.Fatalf("unexpected reparse result: %+v", result.ReparseAfterRender)
			}
			if rawRenderReport, ok := expected["render_report"]; ok {
				expectedRenderReport := decodeFixtureValue[Merge3RenderReport](t, rawRenderReport)
				if result.RenderReport != expectedRenderReport {
					t.Fatalf("unexpected render report: got=%+v expected=%+v", result.RenderReport, expectedRenderReport)
				}
			}
			if rawFormattingPreservation, ok := expected["formatting_preservation"]; ok {
				expectedFormattingPreservation := decodeFixtureValue[FormattingPreservationReport](t, rawFormattingPreservation)
				if result.FormattingPreservation != expectedFormattingPreservation {
					t.Fatalf("unexpected formatting preservation: got=%+v expected=%+v", result.FormattingPreservation, expectedFormattingPreservation)
				}
			}
			if rawSecondaryMetrics, ok := expected["secondary_formatting_metrics"]; ok {
				expectedSecondaryMetrics := decodeFixtureValue[SecondaryFormattingMetricsReport](t, rawSecondaryMetrics)
				if !reflect.DeepEqual(result.SecondaryFormattingMetrics, expectedSecondaryMetrics) {
					t.Fatalf("unexpected secondary formatting metrics: got=%+v expected=%+v", result.SecondaryFormattingMetrics, expectedSecondaryMetrics)
				}
			}
			if rawDefaultDriverEvaluation, ok := expected["default_driver_evaluation"]; ok {
				expectedDefaultDriverEvaluation := decodeFixtureValue[DefaultDriverEvaluation](t, rawDefaultDriverEvaluation)
				if !reflect.DeepEqual(result.DefaultDriverEvaluation, expectedDefaultDriverEvaluation) {
					t.Fatalf("unexpected default driver evaluation: got=%+v expected=%+v", result.DefaultDriverEvaluation, expectedDefaultDriverEvaluation)
				}
			}
			if rawOwnedRegions, ok := expected["owned_regions"].([]any); ok {
				if len(result.OwnedRegions) != len(rawOwnedRegions) {
					t.Fatalf("unexpected owned regions: %+v expected %+v", result.OwnedRegions, rawOwnedRegions)
				}
				for index, rawRegion := range rawOwnedRegions {
					expectedRegion := rawRegion.(map[string]any)
					assertOwnedRegionMatches(t, result.OwnedRegions[index], expectedRegion)
				}
			}

			if result.OK {
				if result.MergedSource == nil {
					t.Fatal("expected merged source")
				}
				var merged any
				if err := json.Unmarshal([]byte(*result.MergedSource), &merged); err != nil {
					t.Fatalf("merged output should parse: %v", err)
				}
				if !reflect.DeepEqual(merged, expected["merged_json"]) {
					t.Fatalf("unexpected merged JSON: got=%+v expected=%+v", merged, expected["merged_json"])
				}
			} else {
				categories := make([]string, 0, len(result.Conflicts))
				paths := make([]string, 0, len(result.Conflicts))
				for _, conflict := range result.Conflicts {
					categories = append(categories, conflict.Category)
					paths = append(paths, conflict.Path)
				}
				if !reflect.DeepEqual(categories, decodeFixtureValue[[]string](t, expected["conflict_categories"])) {
					t.Fatalf("unexpected conflict categories: %+v", categories)
				}
				if !reflect.DeepEqual(paths, decodeFixtureValue[[]string](t, expected["conflict_paths"])) {
					t.Fatalf("unexpected conflict paths: %+v", paths)
				}
				for _, rawNeedle := range decodeFixtureValue[[]string](t, expected["conflicted_source_contains"]) {
					if result.ConflictedSource == nil || !strings.Contains(*result.ConflictedSource, rawNeedle) {
						source := "<nil>"
						if result.ConflictedSource != nil {
							source = *result.ConflictedSource
						}
						t.Fatalf("expected conflicted source to contain %q:\n%s", rawNeedle, source)
					}
				}
				for _, rawNeedle := range decodeFixtureValue[[]string](t, expected["conflicted_source_not_contains"]) {
					if result.ConflictedSource != nil && strings.Contains(*result.ConflictedSource, rawNeedle) {
						t.Fatalf("expected conflicted source not to contain %q:\n%s", rawNeedle, *result.ConflictedSource)
					}
				}
			}
		})
	}
}

func TestGitCommentDeltaSemanticsFixture(t *testing.T) {
	fixture := readFixture(t, "diagnostics", "slice-953-git-comment-delta-semantics", "git-comment-delta-semantics.json")
	contract := fixture["contract"].(map[string]any)
	if contract["package"] != "ast-merge-git" || contract["operation"] != "comment_delta_semantics" {
		t.Fatalf("unexpected contract metadata: %+v", contract)
	}
	owner := fixture["owner"].(map[string]any)

	for _, rawCase := range fixture["cases"].([]any) {
		testCase := rawCase.(map[string]any)
		t.Run(testCase["case_id"].(string), func(t *testing.T) {
			result := MergeCommentDelta(
				optionalString(testCase["base_comment"]),
				optionalString(testCase["ours_comment"]),
				optionalString(testCase["theirs_comment"]),
				owner["path"].(string),
			)
			expected := testCase["expected"].(map[string]any)
			if result.OK != expected["ok"].(bool) {
				t.Fatalf("unexpected ok: %+v", result)
			}
			if len(result.Conflicts) != int(expected["conflict_count"].(float64)) {
				t.Fatalf("unexpected conflicts: %+v", result.Conflicts)
			}
			if rawMerged, ok := expected["merged_comment"]; ok {
				expectedComment := optionalString(rawMerged)
				if !stringPointersEqual(result.MergedComment, expectedComment) {
					t.Fatalf("unexpected merged comment: got=%+v expected=%+v", result.MergedComment, expectedComment)
				}
			}
			if rawCategories, ok := expected["conflict_categories"]; ok {
				categories := make([]string, 0, len(result.Conflicts))
				for _, conflict := range result.Conflicts {
					categories = append(categories, conflict.Category)
				}
				if !reflect.DeepEqual(categories, decodeFixtureValue[[]string](t, rawCategories)) {
					t.Fatalf("unexpected comment conflict categories: %+v", categories)
				}
			}
			if rawOwnerPath, ok := expected["comment_owner_path"]; ok && owner["path"] != rawOwnerPath {
				t.Fatalf("unexpected owner path: %s", owner["path"])
			}
		})
	}
}

func TestOwnedRegionConflictPlacementFixture(t *testing.T) {
	fixture := readFixture(t, "diagnostics", "slice-958-owned-region-conflict-placement", "owned-region-conflict-placement.json")
	cases := fixture["cases"].([]any)
	for _, rawCase := range cases {
		testCase := rawCase.(map[string]any)
		if testCase["language"] == "go" {
			continue
		}
		t.Run(testCase["case_id"].(string), func(t *testing.T) {
			request := Merge3Request{
				BaseSource:         testCase["base_source"].(string),
				OursSource:         testCase["ours_source"].(string),
				TheirsSource:       testCase["theirs_source"].(string),
				PathName:           testCase["path_name"].(string),
				Language:           testCase["language"].(string),
				Dialect:            testCase["language"].(string),
				ProfileID:          testCase["language"].(string) + ".source",
				ConflictMarkerSize: 7,
			}
			if fallbackPolicy, ok := testCase["fallback_policy"].(string); ok {
				request.FallbackPolicy = fallbackPolicy
			}
			if testCase["force_unsafe_region"] == true {
				request.RenderPolicy = "force_unsafe_region"
			}
			result := Merge3(request)
			expected := testCase["expected"].(map[string]any)
			if result.OK != expected["ok"].(bool) {
				t.Fatalf("unexpected ok=%v diagnostics=%+v conflicts=%+v", result.OK, result.Diagnostics, result.Conflicts)
			}
			expectedRegions := expected["owned_regions"].([]any)
			if len(result.OwnedRegions) != len(expectedRegions) {
				t.Fatalf("unexpected owned regions: %+v expected %+v", result.OwnedRegions, expectedRegions)
			}
			for index, rawRegion := range expectedRegions {
				expectedRegion := rawRegion.(map[string]any)
				assertOwnedRegionMatches(t, result.OwnedRegions[index], expectedRegion)
			}
			if rawRenderReport, ok := expected["render_report"].(map[string]any); ok {
				if result.RenderReport.Strategy != rawRenderReport["strategy"].(string) {
					t.Fatalf("unexpected render report: %+v expected %+v", result.RenderReport, rawRenderReport)
				}
			}
			if rawFallbacks, ok := expected["fallbacks"].([]any); ok {
				if len(result.Fallbacks) != len(rawFallbacks) {
					t.Fatalf("unexpected fallbacks: %+v expected %+v", result.Fallbacks, rawFallbacks)
				}
				for index, rawFallback := range rawFallbacks {
					if result.Fallbacks[index] != rawFallback.(string) {
						t.Fatalf("unexpected fallback at %d: %+v expected %+v", index, result.Fallbacks, rawFallbacks)
					}
				}
			}
			if rawNeedles, ok := expected["diagnostics_contain"].([]any); ok {
				diagnosticsJSON, err := json.Marshal(result.Diagnostics)
				if err != nil {
					t.Fatalf("marshal diagnostics: %v", err)
				}
				for _, rawNeedle := range rawNeedles {
					needle := rawNeedle.(string)
					if !strings.Contains(string(diagnosticsJSON), needle) {
						t.Fatalf("expected diagnostics to contain %q: %s", needle, string(diagnosticsJSON))
					}
				}
			}
			if result.ConflictedSource != nil {
				if rawNeedles, ok := expected["conflicted_source_contains"].([]any); ok {
					for _, rawNeedle := range rawNeedles {
						needle := rawNeedle.(string)
						if !strings.Contains(*result.ConflictedSource, needle) {
							t.Fatalf("expected conflicted source to contain %q:\n%s", needle, *result.ConflictedSource)
						}
					}
				}
				if rawNeedles, ok := expected["conflicted_source_not_contains"].([]any); ok {
					for _, rawNeedle := range rawNeedles {
						needle := rawNeedle.(string)
						if strings.Contains(*result.ConflictedSource, needle) {
							t.Fatalf("expected conflicted source not to contain %q:\n%s", needle, *result.ConflictedSource)
						}
					}
				}
			}
			if result.MergedSource != nil {
				if rawNeedles, ok := expected["merged_source_contains"].([]any); ok {
					for _, rawNeedle := range rawNeedles {
						needle := rawNeedle.(string)
						if !strings.Contains(*result.MergedSource, needle) {
							t.Fatalf("expected merged source to contain %q:\n%s", needle, *result.MergedSource)
						}
					}
				}
				if rawNeedles, ok := expected["merged_source_not_contains"].([]any); ok {
					for _, rawNeedle := range rawNeedles {
						needle := rawNeedle.(string)
						if strings.Contains(*result.MergedSource, needle) {
							t.Fatalf("expected merged source not to contain %q:\n%s", needle, *result.MergedSource)
						}
					}
				}
			}
		})
	}
}

func assertOwnedRegionMatches(t *testing.T, region OwnedRegionReport, expected map[string]any) {
	t.Helper()
	if region.OwnerPath != expected["owner_path"].(string) ||
		region.RegionKind != expected["region_kind"].(string) ||
		region.CanReplace != expected["can_replace"].(bool) ||
		region.CanLineMerge != expected["can_line_merge"].(bool) ||
		region.RequiresReparse != expected["requires_reparse"].(bool) {
		t.Fatalf("unexpected owned region: %+v expected %+v", region, expected)
	}
	expectedLineRange := expectedSourceRange(expected["line_range"])
	if region.LineRange != expectedLineRange {
		t.Fatalf("unexpected line range: %+v expected %+v", region.LineRange, expectedLineRange)
	}
	expectedAttachedSpans := expected["attached_spans"].([]any)
	if len(region.AttachedSpans) != len(expectedAttachedSpans) {
		t.Fatalf("unexpected attached spans: %+v expected %+v", region.AttachedSpans, expectedAttachedSpans)
	}
	for index, rawSpan := range expectedAttachedSpans {
		expectedSpan := rawSpan.(map[string]any)
		if region.AttachedSpans[index].Kind != expectedSpan["kind"].(string) {
			t.Fatalf("unexpected attached span: %+v expected %+v", region.AttachedSpans[index], expectedSpan)
		}
		expectedSpanLineRange := expectedSourceRange(expectedSpan["line_range"])
		if region.AttachedSpans[index].LineRange != expectedSpanLineRange {
			t.Fatalf("unexpected attached span line range: %+v expected %+v", region.AttachedSpans[index], expectedSpan)
		}
	}
	if region.NodeID == "" || region.BackendID == "" || region.ParserIdentity == "" {
		t.Fatalf("owned region is missing identity fields: %+v", region)
	}
	if region.ByteRange.Start < 0 || region.ByteRange.End <= region.ByteRange.Start {
		t.Fatalf("owned region byte range is invalid: %+v", region)
	}
}

func expectedSourceRange(raw any) SourceRange {
	switch value := raw.(type) {
	case []any:
		return SourceRange{Start: int(value[0].(float64)), End: int(value[1].(float64))}
	case map[string]any:
		return SourceRange{Start: int(value["start"].(float64)), End: int(value["end"].(float64))}
	default:
		return SourceRange{}
	}
}

func optionalString(raw any) *string {
	if raw == nil {
		return nil
	}
	value := raw.(string)
	return &value
}

func TestGoMerge3FixtureAcrossNativeBackends(t *testing.T) {
	fixture := readFixture(t, "go", "slice-952-go-merge3", "go-merge3.json")
	for _, rawCase := range fixture["cases"].([]any) {
		testCase := rawCase.(map[string]any)
		t.Run(testCase["case_id"].(string), func(t *testing.T) {
			request := Merge3Request{
				BaseSource: testCase["base_source"].(string), OursSource: testCase["ours_source"].(string),
				TheirsSource: testCase["theirs_source"].(string), Language: "go",
			}
			expected := testCase["expected"].(map[string]any)
			defaultResult := Merge3(request)
			for _, backend := range []gomerge.GoBackend{gomerge.BackendTreeSitter, gomerge.BackendGoParser, gomerge.BackendGoDST} {
				t.Run(string(backend), func(t *testing.T) {
					result := Merge3GoWithBackend(request, backend)
					if result.OK != expected["ok"].(bool) || len(result.Conflicts) != int(expected["conflict_count"].(float64)) {
						t.Fatalf("unexpected result: %+v", result)
					}
					if !reflect.DeepEqual(result.MergedSource, defaultResult.MergedSource) ||
						!reflect.DeepEqual(result.ConflictedSource, defaultResult.ConflictedSource) {
						t.Fatal("Go backends produced different walk outputs")
					}
					if result.RenderReport.BackendID != string(backend) || result.CoreResult == nil ||
						result.CoreResult.Provider == nil || result.CoreResult.Provider.ProviderID == nil ||
						*result.CoreResult.Provider.ProviderID != "kernel.go" {
						t.Fatalf("missing kernel provider evidence: %+v", result.RenderReport)
					}
					if !result.OK {
						if result.ConflictedSource == nil || !strings.Contains(*result.ConflictedSource, "<<<<<<< ours") {
							t.Fatalf("missing canonical conflict review: %+v", result)
						}
						return
					}
					if result.ReparseAfterRender == nil || !*result.ReparseAfterRender || result.MergedSource == nil {
						t.Fatalf("missing verified merged source: %+v", result)
					}
					for _, rawNeedle := range expected["must_contain"].([]any) {
						if !strings.Contains(*result.MergedSource, rawNeedle.(string)) {
							t.Fatalf("expected %q in merged source:\n%s", rawNeedle, *result.MergedSource)
						}
					}
					if absent, ok := expected["must_not_contain"].([]any); ok {
						for _, rawNeedle := range absent {
							if strings.Contains(*result.MergedSource, rawNeedle.(string)) {
								t.Fatalf("unexpected %q in merged source:\n%s", rawNeedle, *result.MergedSource)
							}
						}
					}
				})
			}
		})
	}
}

func TestGoMerge3LocalizesConflictsWithoutDiscardingIndependentEdits(t *testing.T) {
	request := Merge3Request{
		Language:     "go",
		BaseSource:   "package main\n\nfunc value() int { return 1 }\n\nfunc other() int { return 2 }\n",
		OursSource:   "package main\n\nfunc value() int { return 3 }\n\nfunc other() int { return 2 }\n",
		TheirsSource: "package main\n\nfunc value() int { return 4 }\n\nfunc other() int { return 5 }\n",
	}
	for _, backend := range []gomerge.GoBackend{gomerge.BackendTreeSitter, gomerge.BackendGoParser, gomerge.BackendGoDST} {
		t.Run(string(backend), func(t *testing.T) {
			result := Merge3GoWithBackend(request, backend)
			if result.OK || len(result.Conflicts) != 1 || result.ConflictedSource == nil {
				t.Fatalf("expected one conflict: %+v", result)
			}
			output := *result.ConflictedSource
			if !strings.HasPrefix(output, "package main\n") ||
				!strings.HasSuffix(output, "func other() int { return 5 }\n") {
				t.Fatalf("conflict markers moved outside their scope:\n%s", output)
			}
		})
	}
}
