package astmerge

// MergePreference selects which side supplies a differing matched leaf in a
// directional merge. The default ("destination") keeps the destination's bytes.
type MergePreference string

const (
	PreferenceDestination MergePreference = "destination"
	PreferenceTemplate    MergePreference = "template"
)

// MergeOptions configures directional (template-into-destination) merges.
type MergeOptions struct {
	Preference           MergePreference
	AddTemplateOnlyNodes *bool
}
