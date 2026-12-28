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
