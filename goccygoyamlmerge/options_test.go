package goccygoyamlmerge

import (
	"testing"

	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/yamlmerge"
)

func TestMergeYAMLWithOptionsForwardsTwoWayOptions(t *testing.T) {
	template := "host: template.local\nextra: true\n"
	destination := "host: dest.local\n"

	addTemplateOnly := false
	result := MergeYAMLWithOptions(template, destination, yamlmerge.DialectYAML, astmerge.MergeOptions{
		Preference:           astmerge.PreferenceTemplate,
		AddTemplateOnlyNodes: &addTemplateOnly,
	})
	if !result.OK || result.Output == nil || *result.Output != "host: template.local\n" {
		t.Fatalf("unexpected goccy merge with options: %+v", result)
	}
}
