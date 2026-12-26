//go:build smcore

package gohost_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/structuredmerge/structuredmerge-go/core"
	"github.com/structuredmerge/structuredmerge-go/internal/corebridge"
	"github.com/structuredmerge/structuredmerge-go/internal/gohost"
)

var goOwners = corebridge.Profile{ProviderID: "kernel.go", ProfileID: "kernel.go.owners.v1", Family: "go"}

type merge3Case struct {
	CaseID       string `json:"case_id"`
	BaseSource   string `json:"base_source"`
	OursSource   string `json:"ours_source"`
	TheirsSource string `json:"theirs_source"`
}

func merge3Cases(t *testing.T) []merge3Case {
	t.Helper()
	path := filepath.Join("..", "..", "..", "fixtures", "go", "slice-952-go-merge3", "go-merge3.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var fixture struct {
		Cases []merge3Case `json:"cases"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	return fixture.Cases
}

func hosts(t *testing.T) map[string]string {
	t.Helper()
	parser, err := gohost.GoParser()
	if err != nil {
		t.Fatal(err)
	}
	dst, err := gohost.GoDST()
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{"go-parser": parser, "go-dst": dst}
}

// shape is what must not depend on which parser fed core.
type shape struct {
	Ok        bool
	Output    string
	Conflicts int
	Analysis  any
}

func run(t *testing.T, backend string, policy core.OperationPolicy, sources map[core.SourceRole]string) shape {
	t.Helper()
	result, err := corebridge.Execute(corebridge.Request{
		Profile: goOwners, Dialect: "go", ParserLanguage: "go", ParserBackend: backend,
		Policy: policy, Sources: sources,
	})
	if err != nil {
		t.Fatalf("execute with %q: %v", backend, err)
	}
	observed := shape{Ok: result.Ok, Conflicts: len(result.Conflicts)}
	if result.Output != nil {
		observed.Output = *result.Output
	}
	if result.Analysis != nil {
		var owners []map[string]any
		if err := json.Unmarshal(result.Analysis.Extra["owners"], &owners); err != nil {
			t.Fatalf("decode owners: %v", err)
		}
		// Node IDs are each parser's own; everything else must agree.
		for _, owner := range owners {
			delete(owner, "node_id")
			delete(owner, "node_ids")
		}
		observed.Analysis = owners
	}
	if !result.Ok && len(result.Conflicts) == 0 {
		t.Fatalf("core rejected the operation with %q: %+v", backend, corebridge.Diagnostics(result))
	}
	return observed
}

// Core must reach the same analysis and the same three-way merge whether the
// parse came from tree-sitter or from a parser hosted by this module.
func TestHostedParsersMatchTreeSitterThroughCore(t *testing.T) {
	merge3 := core.NewOperationPolicyMerge3(core.ThreeWayMergePolicy{RenderPolicy: "source-preserving"})
	for name, backend := range hosts(t) {
		for _, fixture := range merge3Cases(t) {
			t.Run(name+"/"+fixture.CaseID, func(t *testing.T) {
				for role, source := range map[string]string{
					"base": fixture.BaseSource, "ours": fixture.OursSource, "theirs": fixture.TheirsSource,
				} {
					sources := map[core.SourceRole]string{core.SourceRoleSource: source}
					want := run(t, "", corebridge.AnalyzePolicy(), sources)
					if got := run(t, backend, corebridge.AnalyzePolicy(), sources); !reflect.DeepEqual(got, want) {
						t.Errorf("%s analysis differs\n got: %+v\nwant: %+v", role, got, want)
					}
				}
				sources := map[core.SourceRole]string{
					core.SourceRoleBase: fixture.BaseSource, core.SourceRoleOurs: fixture.OursSource,
					core.SourceRoleTheirs: fixture.TheirsSource,
				}
				want := run(t, "", merge3, sources)
				if got := run(t, backend, merge3, sources); !reflect.DeepEqual(got, want) {
					t.Errorf("merge3 differs\n got: %+v\nwant: %+v", got, want)
				}
			})
		}
	}
}

const everyOwnerKind = "// Package demo exercises every owner kind.\n" +
	"package demo\n\n" +
	"import (\n\t\"fmt\"\n\t. \"math\"\n\t_ \"embed\"\n\tstr \"strings\"\n)\n\n" +
	"import raw `os`\n\n" +
	"// Limit is documented.\nconst Limit = 3 // trailing\n\n" +
	"const (\n\tA, B = 1, 2\n\tC    = 3\n)\n\n" +
	"var single int\n\nvar x, y = 1, 2\n\n" +
	"var (\n\tgrouped  = str.ToUpper(\"a\")\n\tgrouped2 = Pi\n)\n\n" +
	"type Box[T any] struct{ value T }\n\n" +
	"type Alias = Box[int]\n\n" +
	"type (\n\tFirst  int\n\tSecond string\n)\n\n" +
	"// Get has a doc comment.\nfunc (b *Box[T]) Get() T {\n\t// inside\n\treturn b.value\n}\n\n" +
	"func (First) Name() string { return fmt.Sprint(raw.Args) }\n\n" +
	"func main() {\n\tfmt.Println(single, x, y, grouped, grouped2, Limit, A, B, C)\n}\n"

// The fixtures only hold functions and imports; this covers the remaining
// declaration forms core gives an identity to.
func TestHostedParsersMatchTreeSitterOnEveryOwnerKind(t *testing.T) {
	sources := map[core.SourceRole]string{core.SourceRoleSource: everyOwnerKind}
	want := run(t, "", corebridge.AnalyzePolicy(), sources)
	if owners, _ := want.Analysis.([]map[string]any); len(owners) != 14 {
		t.Fatalf("tree-sitter analysis found %d owners, want 14", len(owners))
	}
	for name, backend := range hosts(t) {
		if got := run(t, backend, corebridge.AnalyzePolicy(), sources); !reflect.DeepEqual(got, want) {
			t.Errorf("%s analysis differs\n got: %+v\nwant: %+v", name, got, want)
		}
	}
}

func TestHostedParsersReportSyntaxErrors(t *testing.T) {
	for name, backend := range hosts(t) {
		result, err := corebridge.Execute(corebridge.Request{
			Profile: goOwners, Dialect: "go", ParserLanguage: "go", ParserBackend: backend,
			Policy:  corebridge.AnalyzePolicy(),
			Sources: map[core.SourceRole]string{core.SourceRoleSource: "package demo\n\nfunc broken( {\n"},
		})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if result.Ok {
			t.Errorf("%s: core accepted a source that does not parse", name)
		}
	}
}
