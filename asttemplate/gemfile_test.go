package asttemplate

import (
	"testing"

	"github.com/structuredmerge/structuredmerge-go/astmerge"
)

// A Gemfile's gem declarations pair by the gem's name, so a changed
// requirement is one declaration rather than two.
func TestDefaultRubyAdapterReadsAGemfile(t *testing.T) {
	template := "gem \"rake\", \"~> 13.0\"\n"
	destination := "gem \"rake\", \"~> 12.0\"\n"
	entry := astmerge.TemplateExecutionPlanEntry{PreparedTemplateContent: &template, DestinationContent: &destination}
	entry.Classification.FileType = "gemfile"
	result := DefaultFamilyMergeAdapterRegistry("ruby")["ruby"](entry)
	if !result.OK || result.Output == nil || *result.Output != destination {
		t.Fatalf("unexpected merge: %+v", result)
	}
}
