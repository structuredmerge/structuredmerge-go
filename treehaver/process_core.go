//go:build smcore

package treehaver

import "github.com/structuredmerge/structuredmerge-go/core"

// ProcessWithLanguagePack extracts structure and import records through core's
// process_source, which recovers module paths from tree-sitter-language-pack's
// whole-statement import records.
func ProcessWithLanguagePack(request ProcessRequest) ParseResult[LanguagePackProcessAnalysis] {
	report := core.ProcessSource(request.Source, request.Language)
	if report == nil {
		return languagePackProcessFailure(request.Language, "structuredmerge core returned no process report")
	}
	diagnostics := make([]Diagnostic, 0, len(report.Diagnostics))
	for _, item := range report.Diagnostics {
		diagnostics = append(diagnostics, Diagnostic{Severity: DiagnosticSeverity(item.Severity),
			Category: DiagnosticCategory(item.Category), Message: item.Message})
	}
	if !report.Ok {
		if len(diagnostics) == 0 {
			return languagePackProcessFailure(request.Language, "tree-sitter-language-pack could not process "+request.Language)
		}
		return ParseResult[LanguagePackProcessAnalysis]{OK: false, Diagnostics: diagnostics}
	}
	analysis := LanguagePackProcessAnalysis{
		Language:    report.Language,
		Structure:   make([]ProcessStructureItem, 0, len(report.Structure)),
		Imports:     make([]ProcessImportInfo, 0, len(report.Imports)),
		Diagnostics: make([]ProcessDiagnostic, 0, len(report.SyntaxDiagnostics)),
		BackendRef:  KreuzbergLanguagePackBackend,
	}
	for _, item := range report.Structure {
		structure := ProcessStructureItem{Kind: item.Kind, Span: processSpanFromCore(item.Span)}
		if item.Name != nil {
			structure.Name = *item.Name
		}
		analysis.Structure = append(analysis.Structure, structure)
	}
	for _, item := range report.Imports {
		analysis.Imports = append(analysis.Imports, ProcessImportInfo{Source: item.Source, SourceKind: item.SourceKind,
			Items: append([]string{}, item.Items...), Span: processSpanFromCore(item.Span)})
	}
	for _, item := range report.SyntaxDiagnostics {
		analysis.Diagnostics = append(analysis.Diagnostics, ProcessDiagnostic{Message: item.Message, Severity: item.Severity})
	}
	return ParseResult[LanguagePackProcessAnalysis]{OK: true, Diagnostics: diagnostics, Analysis: &analysis}
}

func processSpanFromCore(span *core.ProcessReportSpan) ProcessSpan {
	if span == nil {
		return ProcessSpan{}
	}
	return ProcessSpan{StartByte: int(span.StartByte), EndByte: int(span.EndByte), StartRow: int(span.StartRow),
		StartCol: int(span.StartCol), EndRow: int(span.EndRow), EndCol: int(span.EndCol)}
}

func languagePackProcessFailure(language, message string) ParseResult[LanguagePackProcessAnalysis] {
	return ParseResult[LanguagePackProcessAnalysis]{OK: false, Diagnostics: []Diagnostic{{
		Severity: SeverityError, Category: CategoryUnsupportedFeature, Message: message + " (" + language + ")."}}}
}
