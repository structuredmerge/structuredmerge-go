package goparsermerge

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	goparser "go/parser"
	"go/token"
	"regexp"
	"slices"
	"strconv"

	"github.com/structuredmerge/structuredmerge-go/astmerge"
	"github.com/structuredmerge/structuredmerge-go/gomerge"
	"github.com/structuredmerge/structuredmerge-go/internal/goanalysis"
	"github.com/structuredmerge/structuredmerge-go/treehaver"
)

const BackendGoParser = "go-parser"

type GoBackendFeatureProfile struct {
	Family            string
	SupportedDialects []gomerge.GoDialect
	SupportedPolicies []astmerge.PolicyReference
	Backend           string
	BackendRef        *treehaver.BackendReference
}

func init() {
	treehaver.RegisterBackend(treehaver.BackendReference{ID: BackendGoParser, Family: "native"})
}

func unsupportedFeature(message string) astmerge.Diagnostic {
	return astmerge.Diagnostic{
		Severity: astmerge.SeverityError,
		Category: astmerge.CategoryUnsupportedFeature,
		Message:  message,
	}
}

func parseError(message string) astmerge.Diagnostic {
	return astmerge.Diagnostic{
		Severity: astmerge.SeverityError,
		Category: astmerge.CategoryParseError,
		Message:  message,
	}
}

func destinationWinsArrayPolicy() astmerge.PolicyReference {
	return astmerge.PolicyReference{Surface: astmerge.PolicySurfaceArray, Name: "destination_wins_array"}
}

func GoFeatureProfileInfo() gomerge.GoFeatureProfile {
	return gomerge.GoFeatureProfileInfo()
}

func AvailableGoBackends() []string {
	return []string{BackendGoParser}
}

func GoBackendFeatureProfileInfo() GoBackendFeatureProfile {
	return GoBackendFeatureProfile{
		Family:            "go",
		SupportedDialects: []gomerge.GoDialect{gomerge.DialectGo},
		SupportedPolicies: []astmerge.PolicyReference{destinationWinsArrayPolicy()},
		Backend:           BackendGoParser,
		BackendRef:        &treehaver.BackendReference{ID: BackendGoParser, Family: "native"},
	}
}

func GoPlanContext() astmerge.ConformanceFamilyPlanContext {
	return astmerge.ConformanceFamilyPlanContext{
		FamilyProfile: astmerge.FamilyFeatureProfile{
			Family:            "go",
			SupportedDialects: []string{"go"},
			SupportedPolicies: []astmerge.PolicyReference{destinationWinsArrayPolicy()},
		},
		FeatureProfile: &astmerge.ConformanceFeatureProfileView{
			Backend:           BackendGoParser,
			SupportsDialects:  true,
			SupportedPolicies: []astmerge.PolicyReference{destinationWinsArrayPolicy()},
		},
	}
}

func ParseGo(source string, dialect gomerge.GoDialect, backend ...string) astmerge.ParseResult[gomerge.GoAnalysis] {
	requested := BackendGoParser
	if len(backend) > 0 && backend[0] != "" {
		requested = backend[0]
	}
	if requested != BackendGoParser {
		return astmerge.ParseResult[gomerge.GoAnalysis]{
			OK:          false,
			Diagnostics: []astmerge.Diagnostic{unsupportedFeature(fmt.Sprintf("Unsupported Go backend %s.", requested))},
		}
	}
	if dialect != gomerge.DialectGo {
		return astmerge.ParseResult[gomerge.GoAnalysis]{
			OK:          false,
			Diagnostics: []astmerge.Diagnostic{unsupportedFeature(fmt.Sprintf("Unsupported Go dialect %s.", dialect))},
		}
	}

	return parseGoNative(source)
}

func MatchGoOwners(template, destination gomerge.GoAnalysis) gomerge.GoOwnerMatchResult {
	return gomerge.MatchGoOwners(template, destination)
}

func MergeGo(templateSource string, destinationSource string, dialect gomerge.GoDialect, backend ...string) astmerge.MergeResult[string] {
	requested := BackendGoParser
	if len(backend) > 0 && backend[0] != "" {
		requested = backend[0]
	}
	if requested != BackendGoParser {
		return astmerge.MergeResult[string]{
			OK:          false,
			Diagnostics: []astmerge.Diagnostic{unsupportedFeature(fmt.Sprintf("Unsupported Go backend %s.", requested))},
		}
	}

	return gomerge.MergeGoWithParser(templateSource, destinationSource, dialect, func(source string, parseDialect gomerge.GoDialect) astmerge.ParseResult[gomerge.GoAnalysis] {
		return ParseGo(source, parseDialect)
	})
}

func ApplyEditProjection(request treehaver.EditProjectionExecutionRequest) treehaver.EditProjectionExecutionResult {
	if request.ProviderID != BackendGoParser || request.BackendRef.ID != BackendGoParser {
		return treehaver.BuildEditProjectionExecutionResult(request.Source, nil, []treehaver.ProviderDiagnostic{{
			Severity: "error",
			Category: "unsupported_feature",
			Code:     "provider_edit_projection_unsupported",
			Message:  fmt.Sprintf("provider %s does not support edit projection execution", request.ProviderID),
			Path:     "provider_id",
			Blocking: true,
		}})
	}
	if request.Language != "go" {
		return treehaver.BuildEditProjectionExecutionResult(request.Source, nil, []treehaver.ProviderDiagnostic{{
			Severity: "error",
			Category: "unsupported_feature",
			Code:     "edit_projection_language_unsupported",
			Message:  fmt.Sprintf("language %s is not supported by go/parser edit projection", request.Language),
			Path:     "language",
			Blocking: true,
		}})
	}
	if len(request.Operations) != 1 {
		return treehaver.BuildEditProjectionExecutionResult(request.Source, nil, []treehaver.ProviderDiagnostic{{
			Severity: "error",
			Category: "unsupported_feature",
			Code:     "edit_projection_batch_unsupported",
			Message:  "go/parser edit projection currently supports exactly one operation",
			Path:     "operations",
			Blocking: true,
		}})
	}

	operation := request.Operations[0]
	if operation.Operation != "replace_node" && operation.Operation != "insert_child" && operation.Operation != "delete_node" {
		return treehaver.BuildEditProjectionExecutionResult(request.Source, nil, []treehaver.ProviderDiagnostic{{
			Severity: "error",
			Category: "unsupported_feature",
			Code:     "edit_projection_operation_unsupported",
			Message:  fmt.Sprintf("go/parser edit projection does not support %s", operation.Operation),
			Path:     "operations[0].operation",
			Blocking: true,
		}})
	}

	output, err := applyGoParserNodeOperation(request.Source, operation)
	if err != nil {
		return treehaver.BuildEditProjectionExecutionResult(request.Source, nil, []treehaver.ProviderDiagnostic{{
			Severity: "error",
			Category: "parse_error",
			Code:     "edit_projection_apply_failed",
			Message:  err.Error(),
			Path:     "operations[0]",
			Blocking: true,
		}})
	}

	applied := []treehaver.AppliedEditProjectionOperation{{
		Operation:        operation.Operation,
		TargetNodeID:     operation.TargetNodeID,
		CorrelationKey:   "metadata.go_parser.node_path",
		CorrelationValue: operation.TargetNodePath,
	}}
	return treehaver.BuildEditProjectionExecutionResult(output, applied, nil)
}

func parseGoNative(source string) astmerge.ParseResult[gomerge.GoAnalysis] {
	return goanalysis.Analyze(source, func(fset *token.FileSet, source string) (*ast.File, error) {
		return goparser.ParseFile(fset, "input.go", source, goparser.ParseComments)
	})
}

func applyGoParserNodeOperation(source string, operation treehaver.EditProjectionOperationRequest) (string, error) {
	index, err := declIndex(operation.TargetNodePath)
	if err != nil {
		return "", err
	}

	fset := token.NewFileSet()
	file, err := goparser.ParseFile(fset, "input.go", source, goparser.ParseComments)
	if err != nil {
		return "", err
	}

	switch operation.Operation {
	case "replace_node":
		if index < 0 || index >= len(file.Decls) {
			return "", fmt.Errorf("target node path %s is outside declaration bounds", operation.TargetNodePath)
		}
		replacementDecl, err := parseOneReplacementDecl(operation.ReplacementSource)
		if err != nil {
			return "", err
		}
		file.Decls[index] = replacementDecl
	case "insert_child":
		if index < 0 || index > len(file.Decls) {
			return "", fmt.Errorf("target node path %s is outside declaration insertion bounds", operation.TargetNodePath)
		}
		replacementDecl, err := parseOneReplacementDecl(operation.ReplacementSource)
		if err != nil {
			return "", err
		}
		file.Decls = slices.Insert(file.Decls, index, replacementDecl)
	case "delete_node":
		if index < 0 || index >= len(file.Decls) {
			return "", fmt.Errorf("target node path %s is outside declaration deletion bounds", operation.TargetNodePath)
		}
		file.Decls = slices.Delete(file.Decls, index, index+1)
	default:
		return "", fmt.Errorf("unsupported edit projection operation %s", operation.Operation)
	}

	var buffer bytes.Buffer
	if err := format.Node(&buffer, fset, file); err != nil {
		return "", err
	}
	return buffer.String(), nil
}

func parseOneReplacementDecl(replacementSource string) (ast.Decl, error) {
	replacementFile, err := goparser.ParseFile(token.NewFileSet(), "replacement.go", "package replacement\n\n"+replacementSource, goparser.ParseComments)
	if err != nil {
		return nil, err
	}
	if len(replacementFile.Decls) != 1 {
		return nil, fmt.Errorf("replacement source must contain exactly one declaration")
	}
	return replacementFile.Decls[0], nil
}

func declIndex(targetNodePath string) (int, error) {
	matches := regexp.MustCompile(`^decls\[(\d+)\]$`).FindStringSubmatch(targetNodePath)
	if matches == nil {
		return 0, fmt.Errorf("unsupported go/parser node path %s", targetNodePath)
	}
	index, err := strconv.Atoi(matches[1])
	if err != nil {
		return 0, err
	}
	return index, nil
}
