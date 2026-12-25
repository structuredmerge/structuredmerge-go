//go:build smcore

package astmerge

import "github.com/structuredmerge/structuredmerge-go/core"

// ClassifyTemplateTargetPath classifies a template destination path with core's
// classify_template_target (path inspection only).
func ClassifyTemplateTargetPath(path string) TemplateTargetClassification {
	classification := core.ClassifyTemplateTarget(path)
	if classification == nil {
		return TemplateTargetClassification{DestinationPath: path}
	}
	return TemplateTargetClassification{
		DestinationPath: classification.DestinationPath,
		FileType:        classification.FileType,
		Family:          classification.Family,
		Dialect:         classification.Dialect,
	}
}
