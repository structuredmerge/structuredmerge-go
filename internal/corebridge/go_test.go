package corebridge

import (
	"testing"

	"github.com/structuredmerge/structuredmerge-go/astmerge"
)

func TestMergeGoTemplateReadsASnippetInThePackageOfTheOtherSide(t *testing.T) {
	file := "package tools\n\nfunc Run() {}\n"
	snippet := "func Stop() {}\n"
	expected := "package tools\n\nfunc Stop() {}\n\nfunc Run() {}\n"
	result := MergeGoTemplate(snippet, file, "go", "kreuzberg-language-pack")
	if !result.OK || result.Output == nil || *result.Output != expected {
		t.Fatalf("unexpected merge: %+v %q", result, deref(result.Output))
	}
	if result = MergeGoTemplate(file, snippet, "go", "kreuzberg-language-pack"); !result.OK || result.Output == nil {
		t.Fatalf("unexpected merge: %+v %q", result, deref(result.Output))
	}
}

func deref(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}

func TestATemplateMergeReportsATextFallback(t *testing.T) {
	result := MergeTemplate(YAML, "yaml", "yaml", "b: 1\n", ":\n  - [\n")
	if !result.OK || len(result.Diagnostics) != 1 || result.Diagnostics[0].Category != astmerge.CategoryFallbackApplied {
		t.Fatalf("unexpected merge: %+v", result)
	}
}
