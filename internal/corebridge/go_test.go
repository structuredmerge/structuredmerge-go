package corebridge

import (
	"strings"
	"testing"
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

func TestMergeYAMLTemplateAlignsMismatchedIndentation(t *testing.T) {
	result := MergeTemplate(YAML, "yaml", "yaml", "b: 1\n", "  a: 1\n")
	if !result.OK || result.Output == nil || len(result.Diagnostics) != 0 {
		t.Fatalf("unexpected merge: %+v", result)
	}
	if !strings.Contains(*result.Output, "  a: 1\n") || !strings.Contains(*result.Output, "  b: 1\n") {
		t.Fatalf("expected aligned YAML output, got %q", *result.Output)
	}
}
