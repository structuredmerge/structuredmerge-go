// Package gohost hosts Go's own parsers inside StructuredMerge core.
//
// Core owns Go analysis and merging. It reads a parse as tree-sitter-go
// shaped facts (source_file, package_clause, import_declaration,
// function_declaration, ...), so each host here parses with its native
// library and reports the top-level structure in that vocabulary. Nothing
// below a declaration's identity is projected: core treats a declaration as
// one whole owner and takes its text from the source bytes.
package gohost

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/scanner"
	"go/token"
	"runtime"
	"sort"
	"sync"

	"github.com/structuredmerge/structuredmerge-go/core"
)

// Provider IDs of the hosted parsers, usable as a core parser selection.
const (
	GoParserID = "structuredmerge-go.go-parser"
	GoDSTID    = "structuredmerge-go.go-dst"
)

// parseFunc returns the syntax tree and the declarations to report, in the
// order the native library yields them.
type parseFunc func(fset *token.FileSet, data []byte) (*ast.File, []ast.Decl, error)

type host struct {
	id, pkg, version string
	parse            parseFunc
}

func (h *host) Name() string      { return h.id }
func (h *host) Version() string   { return h.version }
func (h *host) Initialize() error { return nil }
func (h *host) Shutdown() error   { return nil }

func (h *host) Descriptor() (core.ParserProviderDescriptor, error) {
	return core.ParserProviderDescriptor{
		ID: h.id, Family: "native", Runtime: "go", Package: h.pkg, PackageVersion: h.version,
		Parser: h.pkg, ParserVersion: h.version, Languages: []string{"go"}, Dialects: []string{},
		Contracts:    []string{"structuredmerge.parse-result/v1"},
		Capabilities: []string{"comments", "diagnostics", "native_extensions", "source_spans"},
		ProbeID:      h.id, Metadata: map[string]json.RawMessage{},
		Extensions: []core.NativeExtension{nativeNode("")},
	}, nil
}

func (h *host) ProbeBatch(request core.ProbeBatchRequest) (core.ProbeBatchResult, error) {
	items := make([]core.ParserProbeResult, len(request.Items))
	for index := range items {
		items[index] = core.ParserProbeResult{Available: true, Loadable: true}
	}
	return core.ProbeBatchResult{Items: items}, nil
}

func (h *host) ParseBatch(request core.ParseBatchRequest) (core.ParseBatchResult, error) {
	items := make([]core.ParseOutput, 0, len(request.Items))
	for _, item := range request.Items {
		if item.Source == nil || item.Source.Descriptor == nil {
			return core.ParseBatchResult{}, fmt.Errorf("parse request %s has no source", item.RequestID)
		}
		items = append(items, h.parseOne(item))
	}
	return core.ParseBatchResult{Items: items}, nil
}

func (h *host) parseOne(item core.ParseRequest) core.ParseOutput {
	data := item.Source.Bytes
	output := core.ParseOutput{
		RequestID: item.RequestID, Source: item.Source.Descriptor,
		Nodes: []core.ParseNode{}, Comments: []core.ParseComment{}, Diagnostics: []core.ParseDiagnostic{},
		Extensions: []core.NativeExtension{}, Metadata: map[string]json.RawMessage{},
	}
	fset := token.NewFileSet()
	file, decls, err := h.parse(fset, data)
	if err != nil {
		output.Diagnostics = syntaxDiagnostics(err, item.Source.Descriptor.Role)
		return output
	}
	projection := newProjection(fset, data)
	projection.file(file, decls)
	output.Ok = true
	output.RootID = core.Ptr("n0")
	output.Nodes, output.Comments = projection.flatten()
	return output
}

// syntaxDiagnostics reports a failed parse. No tree accompanies it: these
// hosts do not claim partial trees.
func syntaxDiagnostics(err error, role core.SourceRole) []core.ParseDiagnostic {
	messages := []string{err.Error()}
	if list, ok := err.(scanner.ErrorList); ok && len(list) > 0 {
		messages = messages[:0]
		for _, item := range list {
			messages = append(messages, item.Error())
		}
	}
	diagnostics := make([]core.ParseDiagnostic, 0, len(messages))
	for index, message := range messages {
		diagnostics = append(diagnostics, core.ParseDiagnostic{
			ID: fmt.Sprintf("go.syntax.%d", index), Severity: core.ParseSeverityError, Category: "parse_error",
			Message: message, SourceRole: role, Blocking: true, Metadata: map[string]json.RawMessage{},
		})
	}
	return diagnostics
}

// nativeNode is the extension that names the go/ast node a projected node
// came from, so the tree-sitter vocabulary does not hide the native type.
func nativeNode(goType string) core.NativeExtension {
	payload := json.RawMessage(`{}`)
	if goType != "" {
		payload, _ = json.Marshal(map[string]string{"type": goType})
	}
	return core.NativeExtension{
		Schema: "structuredmerge-go.ast.node/v1", Namespace: "go/ast",
		Capabilities: []string{"node_type"}, Payload: payload,
	}
}

// item is one projected node before IDs are assigned.
type item struct {
	kind       string
	native     string
	start, end int
	role       core.NodeRole
	named      bool
	field      string
	children   []*item
}

type projection struct {
	fset *token.FileSet
	data []byte
	root *item
}

func newProjection(fset *token.FileSet, data []byte) *projection {
	return &projection{fset: fset, data: data, root: &item{
		kind: "source_file", end: len(data), role: core.NodeRoleStructural, named: true}}
}

func (p *projection) offset(pos token.Pos) int { return p.fset.PositionFor(pos, false).Offset }

func (p *projection) node(parent *item, kind string, start, end token.Pos) *item {
	child := &item{kind: kind, start: p.offset(start), end: p.offset(end), role: core.NodeRoleStructural, named: true}
	parent.children = append(parent.children, child)
	return child
}

func (p *projection) named(parent *item, kind, field string, node ast.Node) *item {
	child := p.node(parent, kind, node.Pos(), node.End())
	child.field, child.native = field, fmt.Sprintf("%T", node)
	return child
}

// syntax reports an unnamed grammar token by its source range.
func (p *projection) syntax(parent *item, kind string, pos token.Pos) {
	child := p.node(parent, kind, pos, pos+token.Pos(len(kind)))
	child.role, child.named = core.NodeRoleDelimiter, false
}

func (p *projection) file(file *ast.File, decls []ast.Decl) {
	clause := p.node(p.root, "package_clause", file.Package, file.Name.End())
	p.named(clause, "package_identifier", "", file.Name)

	owners := make([]*item, 0, len(decls))
	for _, decl := range decls {
		if owner := p.decl(decl); owner != nil {
			owners = append(owners, owner)
		}
	}
	for _, group := range file.Comments {
		for _, comment := range group.List {
			start, end := p.offset(comment.Pos()), p.offset(comment.End())
			parent := p.root
			for _, owner := range owners {
				if owner.start <= start && end <= owner.end {
					parent = owner
					for _, child := range owner.children {
						if child.kind == "import_spec_list" && child.start <= start && end <= child.end {
							parent = child
							break
						}
					}
					break
				}
			}
			parent.children = append(parent.children, &item{
				kind: "comment", start: start, end: end, role: core.NodeRoleComment, named: true})
		}
	}
}

func (p *projection) decl(decl ast.Decl) *item {
	switch decl := decl.(type) {
	case *ast.FuncDecl:
		if decl.Recv == nil {
			owner := p.named(p.root, "function_declaration", "", decl)
			p.named(owner, "identifier", "name", decl.Name)
			return owner
		}
		owner := p.named(p.root, "method_declaration", "", decl)
		receiver := p.named(owner, "parameter_list", "receiver", decl.Recv)
		for _, field := range decl.Recv.List {
			parameter := p.named(receiver, "parameter_declaration", "", field)
			if name := receiverType(field.Type); name != nil {
				kind := "type_identifier"
				switch field.Type.(type) {
				case *ast.StarExpr:
					kind = "pointer_type"
				case *ast.IndexExpr, *ast.IndexListExpr:
					kind = "generic_type"
				}
				typeNode := p.named(parameter, kind, "type", field.Type)
				if kind != "type_identifier" {
					p.named(typeNode, "type_identifier", "", name)
				}
			}
		}
		p.named(owner, "field_identifier", "name", decl.Name)
		return owner
	case *ast.GenDecl:
		return p.genDecl(decl)
	}
	return nil
}

// receiverType finds the receiver's base type name through pointers and
// type arguments: `*T`, `T[K]` and `*T[K, V]` all name T.
func receiverType(expr ast.Expr) *ast.Ident {
	for {
		switch typed := expr.(type) {
		case *ast.Ident:
			return typed
		case *ast.StarExpr:
			expr = typed.X
		case *ast.ParenExpr:
			expr = typed.X
		case *ast.IndexExpr:
			expr = typed.X
		case *ast.IndexListExpr:
			expr = typed.X
		default:
			return nil
		}
	}
}

func (p *projection) genDecl(decl *ast.GenDecl) *item {
	grouped := decl.Lparen.IsValid()
	switch decl.Tok {
	case token.IMPORT:
		owner := p.named(p.root, "import_declaration", "", decl)
		p.syntax(owner, "import", decl.TokPos)
		parent := owner
		if grouped {
			parent = p.node(owner, "import_spec_list", decl.Lparen, decl.Rparen+1)
			p.syntax(parent, "(", decl.Lparen)
			p.syntax(parent, ")", decl.Rparen)
		}
		for _, spec := range decl.Specs {
			spec := spec.(*ast.ImportSpec)
			node := p.named(parent, "import_spec", "", spec)
			if spec.Name != nil {
				kind := "package_identifier"
				switch spec.Name.Name {
				case ".":
					kind = "dot"
				case "_":
					kind = "blank_identifier"
				}
				p.named(node, kind, "name", spec.Name)
			}
			kind := "interpreted_string_literal"
			if len(spec.Path.Value) > 0 && spec.Path.Value[0] == '`' {
				kind = "raw_string_literal"
			}
			p.named(node, kind, "path", spec.Path)
		}
		return owner
	case token.TYPE:
		owner := p.named(p.root, "type_declaration", "", decl)
		if grouped {
			p.syntax(owner, "(", decl.Lparen)
		}
		for _, spec := range decl.Specs {
			spec := spec.(*ast.TypeSpec)
			kind := "type_spec"
			if spec.Assign.IsValid() {
				kind = "type_alias"
			}
			p.named(p.named(owner, kind, "", spec), "type_identifier", "name", spec.Name)
		}
		return owner
	case token.CONST:
		owner := p.named(p.root, "const_declaration", "", decl)
		if grouped {
			p.syntax(owner, "(", decl.Lparen)
		}
		for _, spec := range decl.Specs {
			p.valueSpec(owner, "const_spec", spec.(*ast.ValueSpec))
		}
		return owner
	case token.VAR:
		owner := p.named(p.root, "var_declaration", "", decl)
		parent := owner
		if grouped {
			parent = p.node(owner, "var_spec_list", decl.Lparen, decl.Rparen+1)
		}
		for _, spec := range decl.Specs {
			p.valueSpec(parent, "var_spec", spec.(*ast.ValueSpec))
		}
		return owner
	}
	return nil
}

func (p *projection) valueSpec(parent *item, kind string, spec *ast.ValueSpec) {
	node := p.named(parent, kind, "", spec)
	for _, name := range spec.Names {
		p.named(node, "identifier", "name", name)
	}
}

// flatten assigns IDs in source order and builds core's node records.
func (p *projection) flatten() ([]core.ParseNode, []core.ParseComment) {
	nodes := []core.ParseNode{}
	comments := []core.ParseComment{}
	var visit func(current *item, parent *string) string
	visit = func(current *item, parent *string) string {
		sort.SliceStable(current.children, func(left, right int) bool {
			return current.children[left].start < current.children[right].start
		})
		id := fmt.Sprintf("n%d", len(nodes))
		index := len(nodes)
		nodes = append(nodes, core.ParseNode{
			ID: id, Kind: current.kind, NativeType: current.kind, Role: current.role, Named: current.named,
			Span: p.span(current.start, current.end), ParentID: parent, Children: []core.ChildEdge{},
			SemanticRoles: []string{}, UnsupportedFeatures: []string{},
			Extensions: []core.NativeExtension{}, Metadata: map[string]json.RawMessage{},
		})
		if current.native != "" {
			nodes[index].Extensions = append(nodes[index].Extensions, nativeNode(current.native))
		}
		if current.role == core.NodeRoleComment {
			comments = append(comments, core.ParseComment{
				NodeID: id, NativeKind: "comment", AttachmentHint: core.AttachmentHintUnknown,
				Metadata: map[string]json.RawMessage{},
			})
		}
		for position, child := range current.children {
			edge := core.ChildEdge{NodeID: visit(child, &id), Index: uint64(position)}
			if child.field != "" {
				edge.FieldName = core.Ptr(child.field)
			}
			nodes[index].Children = append(nodes[index].Children, edge)
		}
		return id
	}
	visit(p.root, nil)
	return nodes, comments
}

func (p *projection) span(start, end int) *core.SourceSpan {
	return &core.SourceSpan{
		Range:      &core.ByteRange{StartByte: uint(start), EndByte: uint(end)},
		StartPoint: p.point(start), EndPoint: p.point(end),
	}
}

// point derives row and byte column from the offset, as core does, so a
// position at the end of the file lands on the line after the final newline.
func (p *projection) point(offset int) *core.SourcePoint {
	before := p.data[:offset]
	return &core.SourcePoint{
		Row:    uint(bytes.Count(before, []byte("\n"))),
		Column: uint(offset - 1 - bytes.LastIndexByte(before, '\n')),
	}
}

var (
	registerMu sync.Mutex
	registered = map[string]bool{}
)

func register(h *host) (string, error) {
	registerMu.Lock()
	defer registerMu.Unlock()
	if registered[h.id] {
		return h.id, nil
	}
	if err := core.RegisterParserHostPlugin(h); err != nil {
		return "", fmt.Errorf("register %s with core: %w", h.id, err)
	}
	registered[h.id] = true
	return h.id, nil
}

func goVersion() string { return runtime.Version() }
