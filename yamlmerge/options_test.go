package yamlmerge

import (
	"testing"

	"github.com/structuredmerge/structuredmerge-go/astmerge"
)

func TestMergeYAMLWithOptionsPreferenceTemplateAndAddTemplateOnlyNodes(t *testing.T) {
	template := "host: template.local\nextra: true\n"
	destination := "host: dest.local\n"

	templateWins := MergeYAMLWithOptions(template, destination, DialectYAML, astmerge.MergeOptions{
		Preference: astmerge.PreferenceTemplate,
	})
	if !templateWins.OK || templateWins.Output == nil || *templateWins.Output != "host: template.local\nextra: true\n" {
		t.Fatalf("unexpected template-preference merge: %+v", templateWins)
	}

	addTemplateOnly := false
	noAdditions := MergeYAMLWithOptions(template, destination, DialectYAML, astmerge.MergeOptions{
		Preference:           astmerge.PreferenceDestination,
		AddTemplateOnlyNodes: &addTemplateOnly,
	})
	if !noAdditions.OK || noAdditions.Output == nil || *noAdditions.Output != "host: dest.local\n" {
		t.Fatalf("unexpected no-additions merge: %+v", noAdditions)
	}
}
