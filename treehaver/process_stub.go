//go:build !tspack && !tspack_dev && !smcore

package treehaver

func ProcessWithLanguagePack(request ProcessRequest) ParseResult[LanguagePackProcessAnalysis] {
	return languagePackUnavailable[LanguagePackProcessAnalysis](request.Language)
}
