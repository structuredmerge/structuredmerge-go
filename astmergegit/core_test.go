package astmergegit

import (
	"strings"
	"testing"
)

// Every family pairs what it names, so edits to two neighbouring owners merge
// where a line merge would conflict or misplace them.
func TestMerge3MergesEveryFamily(t *testing.T) {
	for _, testCase := range []struct{ language, path, base string }{
		{"bash", "a.sh", "ONE=1\nTWO=1\n"},
		{"c", "a.c", "int ONE = 1;\nint TWO = 1;\n"},
		{"cpp", "a.hpp", "namespace n {\nint ONE = 1;\nint TWO = 1;\n}\n"},
		{"csharp", "a.cs", "class A {\n    int ONE = 1;\n    int TWO = 1;\n}\n"},
		{"gemfile", "Gemfile", "gem \"a\", \"ONE = 1\"\ngem \"b\", \"TWO = 1\"\n"},
		{"go", "a.go", "package a\n\nvar ONE = 1\nvar TWO = 1\n"},
		{"java", "A.java", "class A {\n    int ONE = 1;\n    int TWO = 1;\n}\n"},
		{"javascript", "a.js", "const ONE = 1;\nconst TWO = 1;\n"},
		{"json", "a.json", "{\n  \"ONE\": 1,\n  \"TWO\": 1\n}\n"},
		{"json5", "a.json5", "{\n  ONE: 1,\n  TWO: 1,\n}\n"},
		{"jsonc", "a.jsonc", "{\n  // kept\n  \"ONE\": 1,\n  \"TWO\": 1\n}\n"},
		{"markdown", "a.md", "# A\n\nONE = 1\n\n# B\n\nTWO = 1\n"},
		{"python", "a.py", "ONE = 1\nTWO = 1\n"},
		{"rbs", "a.rbs", "class A\n  ONE: \"= 1\"\n  TWO: \"= 1\"\nend\n"},
		{"ruby", "a.rb", "ONE = 1\nTWO = 1\n"},
		{"rust", "a.rs", "const ONE: u8 = 1;\nconst TWO: u8 = 1;\n"},
		{"text", "a.txt", "ONE = 1\n\nTWO = 1\n"},
		{"toml", "a.toml", "ONE = 1\nTWO = 1\n"},
		{"tsx", "a.tsx", "const ONE = 1;\nconst TWO = 1;\n"},
		{"typescript", "a.ts", "const ONE = 1;\nconst TWO = 1;\n"},
		{"yaml", "a.yaml", "ONE: 1\nTWO: 1\n"},
	} {
		t.Run(testCase.language, func(t *testing.T) {
			if found := NormalizeLanguage("", testCase.path); found != testCase.language {
				t.Fatalf("%s is read as %s", testCase.path, found)
			}
			edit := func(source string, name string) string {
				at := strings.Index(source, name)
				return source[:at] + strings.Replace(source[at:], "1", "2", 1)
			}
			result := Merge3(Merge3Request{
				PathName: testCase.path, BaseSource: testCase.base,
				OursSource: edit(testCase.base, "ONE"), TheirsSource: edit(testCase.base, "TWO"),
			})
			if expected := edit(edit(testCase.base, "ONE"), "TWO"); !result.OK || result.MergedSource == nil ||
				*result.MergedSource != expected || len(result.Diagnostics) != 0 {
				t.Fatalf("unexpected merge: %+v", result)
			}
		})
	}
	if len(families) != 21 {
		t.Fatalf("add the new family to this test: %d", len(families))
	}
}

func TestMerge3UsesTheAskedMarkerSize(t *testing.T) {
	result := Merge3(Merge3Request{
		PathName: "a.go", ConflictMarkerSize: 12,
		BaseSource:   "package a\n\nvar one = 1\n",
		OursSource:   "package a\n\nvar one = 2\n",
		TheirsSource: "package a\n\nvar one = 3\n",
	})
	if result.OK || result.ConflictedSource == nil ||
		!strings.Contains(*result.ConflictedSource, "\n"+strings.Repeat("<", 12)+" ours\n") {
		t.Fatalf("unexpected conflict: %+v", result)
	}
}

func TestMerge3TreatsARejectedInputAsTheFallbackPolicySays(t *testing.T) {
	request := Merge3Request{
		PathName:     "a.json",
		BaseSource:   "{\n  \"a\": 1,\n  \"b\": 1\n}\n",
		OursSource:   "{\n  \"a\": 2,\n  \"b\": 1\n}\n",
		TheirsSource: "{\n  \"a\": 1,\n  \"b\": 1\n",
	}
	for policy, merged := range map[string]bool{"": true, "line": true, "local": true, "none": false, "full-file": false} {
		request.FallbackPolicy = policy
		result := Merge3(request)
		if result.OK != merged || (result.MergedSource != nil) != merged {
			t.Fatalf("%q: unexpected result: %+v", policy, result)
		}
		if len(result.Diagnostics) != 1 || !strings.HasPrefix(result.Diagnostics[0].Message, "theirs parse error: ") {
			t.Fatalf("%q: unexpected diagnostics: %+v", policy, result.Diagnostics)
		}
	}
}
