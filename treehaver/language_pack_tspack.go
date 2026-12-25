//go:build tspack || tspack_dev

package treehaver

import (
	"fmt"

	tspack "github.com/xberg-io/tree-sitter-language-pack/packages/go"
)

func ensureLanguageAvailable(language string) error {
	if tspack.HasLanguage(language) {
		return nil
	}

	if _, err := tspack.Download([]string{language}); err != nil {
		return err
	}

	if tspack.HasLanguage(language) {
		return nil
	}

	return fmt.Errorf("tree-sitter-language-pack language %q is not available after download", language)
}

func ParseWithLanguagePack(request ParserRequest) ParseResult[LanguagePackAnalysis] {
	if err := ensureLanguageAvailable(request.Language); err != nil {
		return ParseResult[LanguagePackAnalysis]{
			OK: false,
			Diagnostics: []Diagnostic{
				{
					Severity: SeverityError,
					Category: CategoryUnsupportedFeature,
					Message:  err.Error(),
				},
			},
		}
	}

	result, err := tspack.Process(request.Source, tspack.ProcessConfig{
		Language:    request.Language,
		Diagnostics: true,
	})
	if err != nil {
		return ParseResult[LanguagePackAnalysis]{
			OK: false,
			Diagnostics: []Diagnostic{
				{
					Severity: SeverityError,
					Category: CategoryParseError,
					Message:  err.Error(),
				},
			},
		}
	}

	hasError := result.Metrics.ErrorCount > 0 || len(result.Diagnostics) > 0
	if hasError {
		return ParseResult[LanguagePackAnalysis]{
			OK: false,
			Diagnostics: []Diagnostic{
				{
					Severity: SeverityError,
					Category: CategoryParseError,
					Message:  "tree-sitter-language-pack reported syntax errors for " + request.Language + ".",
				},
			},
		}
	}

	analysis := LanguagePackAnalysis{
		Language:   request.Language,
		Dialect:    request.Dialect,
		RootType:   result.Language,
		HasError:   false,
		BackendRef: KreuzbergLanguagePackBackend,
	}
	return ParseResult[LanguagePackAnalysis]{
		OK:          true,
		Diagnostics: []Diagnostic{},
		Analysis:    &analysis,
	}
}
