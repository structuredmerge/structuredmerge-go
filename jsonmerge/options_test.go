package jsonmerge

import (
	"testing"

	"github.com/structuredmerge/structuredmerge-go/astmerge"
)

func TestMergeJSONWithOptionsPreferenceTemplateAndAddTemplateOnlyNodes(t *testing.T) {
	template := "{\n  \"host\": \"template.local\",\n  \"extra\": true\n}\n"
	destination := "{\n  \"host\": \"dest.local\"\n}\n"

	templateWins := MergeJSONWithOptions(template, destination, DialectJSON, astmerge.MergeOptions{
		Preference: astmerge.PreferenceTemplate,
	})
	if !templateWins.OK || templateWins.Output == nil || *templateWins.Output != "{\n  \"host\": \"template.local\",\n  \"extra\": true\n}\n" {
		t.Fatalf("unexpected template-preference merge: %+v", templateWins)
	}

	addTemplateOnly := false
	noAdditions := MergeJSONWithOptions(template, destination, DialectJSON, astmerge.MergeOptions{
		Preference:           astmerge.PreferenceDestination,
		AddTemplateOnlyNodes: &addTemplateOnly,
	})
	if !noAdditions.OK || noAdditions.Output == nil || *noAdditions.Output != "{\n  \"host\": \"dest.local\"\n}\n" {
		t.Fatalf("unexpected no-additions merge: %+v", noAdditions)
	}
}
