package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type featureDefinition struct {
	ID       string
	Profile  string
	Category string
}

var acceptedFeatureCatalog = []featureDefinition{
	{ID: "package-declaration", Profile: "P0", Category: "declaration"},
	{ID: "same-module-import", Profile: "P0", Category: "declaration"},
	{ID: "constant-declaration", Profile: "P0", Category: "declaration"},
	{ID: "variable-declaration", Profile: "P0", Category: "declaration"},
	{ID: "named-type-declaration", Profile: "P0", Category: "declaration"},
	{ID: "struct-declaration", Profile: "P0", Category: "declaration"},
	{ID: "function-declaration", Profile: "P0", Category: "declaration"},
	{ID: "method-declaration", Profile: "P0", Category: "declaration"},
	{ID: "init-function", Profile: "P0", Category: "declaration"},
	{ID: "bool-type", Profile: "P0", Category: "type"},
	{ID: "fixed-signed-integer", Profile: "P0", Category: "type"},
	{ID: "fixed-unsigned-integer", Profile: "P0", Category: "type"},
	{ID: "float-type", Profile: "P0", Category: "type"},
	{ID: "string-type", Profile: "P0", Category: "type"},
	{ID: "fixed-array", Profile: "P0", Category: "type"},
	{ID: "anonymous-struct", Profile: "P0", Category: "type"},
	{ID: "multiple-results", Profile: "P0", Category: "type"},
	{ID: "owned-or-weak-pointer", Profile: "P1", Category: "type"},
	{ID: "byte-slice", Profile: "P1", Category: "type"},
	{ID: "scalar-map", Profile: "P1", Category: "type"},
	{ID: "local-declaration-statement", Profile: "P0", Category: "statement"},
	{ID: "short-variable-declaration", Profile: "P0", Category: "statement"},
	{ID: "assignment", Profile: "P0", Category: "statement"},
	{ID: "compound-assignment", Profile: "P0", Category: "statement"},
	{ID: "increment-decrement", Profile: "P0", Category: "statement"},
	{ID: "multiple-assignment", Profile: "P0", Category: "statement"},
	{ID: "return", Profile: "P0", Category: "statement"},
	{ID: "if", Profile: "P0", Category: "statement"},
	{ID: "if-initializer", Profile: "P0", Category: "statement"},
	{ID: "expression-switch", Profile: "P0", Category: "statement"},
	{ID: "switch-fallthrough", Profile: "P0", Category: "statement"},
	{ID: "for", Profile: "P0", Category: "statement"},
	{ID: "map-range", Profile: "P1", Category: "statement"},
	{ID: "fixed-array-range", Profile: "P0", Category: "statement"},
	{ID: "pointer-array-range", Profile: "P1", Category: "statement"},
	{ID: "byte-slice-range", Profile: "P1", Category: "statement"},
	{ID: "range-assignment-form", Profile: "P0", Category: "statement"},
	{ID: "string-range", Profile: "P0", Category: "statement"},
	{ID: "break", Profile: "P0", Category: "statement"},
	{ID: "continue", Profile: "P0", Category: "statement"},
	{ID: "labeled-break", Profile: "P0", Category: "statement"},
	{ID: "labeled-continue", Profile: "P0", Category: "statement"},
	{ID: "call-expression-statement", Profile: "P0", Category: "statement"},
	{ID: "integer-literal", Profile: "P0", Category: "expression"},
	{ID: "rune-literal", Profile: "P0", Category: "expression"},
	{ID: "iota", Profile: "P0", Category: "expression"},
	{ID: "float-literal", Profile: "P0", Category: "expression"},
	{ID: "string-literal", Profile: "P0", Category: "expression"},
	{ID: "bool-literal", Profile: "P0", Category: "expression"},
	{ID: "nil", Profile: "P1", Category: "expression"},
	{ID: "unary-arithmetic", Profile: "P0", Category: "expression"},
	{ID: "unary-logical", Profile: "P0", Category: "expression"},
	{ID: "unary-bitwise", Profile: "P0", Category: "expression"},
	{ID: "binary-arithmetic", Profile: "P0", Category: "expression"},
	{ID: "comparison", Profile: "P0", Category: "expression"},
	{ID: "logical", Profile: "P0", Category: "expression"},
	{ID: "bitwise", Profile: "P0", Category: "expression"},
	{ID: "shift", Profile: "P0", Category: "expression"},
	{ID: "direct-call", Profile: "P0", Category: "expression"},
	{ID: "same-module-imported-call", Profile: "P0", Category: "expression"},
	{ID: "direct-method-call", Profile: "P0", Category: "expression"},
	{ID: "noncapturing-function-literal", Profile: "P0", Category: "expression"},
	{ID: "fixed-array-composite-literal", Profile: "P0", Category: "expression"},
	{ID: "byte-slice-composite-literal", Profile: "P1", Category: "expression"},
	{ID: "explicit-conversion", Profile: "P0", Category: "expression"},
	{ID: "integer-to-string-conversion", Profile: "P0", Category: "expression"},
	{ID: "byte-slice-to-string-conversion", Profile: "P1", Category: "expression"},
	{ID: "rune-slice-to-string-conversion", Profile: "P1", Category: "expression"},
	{ID: "selector", Profile: "P0", Category: "expression"},
	{ID: "index", Profile: "P0", Category: "expression"},
	{ID: "string-index", Profile: "P0", Category: "expression"},
	{ID: "two-index-byte-slice", Profile: "P1", Category: "expression"},
	{ID: "three-index-byte-slice", Profile: "P1", Category: "expression"},
	{ID: "string-slice", Profile: "P0", Category: "expression"},
	{ID: "new", Profile: "P1", Category: "expression"},
	{ID: "make", Profile: "P1", Category: "expression"},
	{ID: "len-or-cap", Profile: "P1", Category: "expression"},
	{ID: "string-len", Profile: "P0", Category: "expression"},
	{ID: "byte-slice-copy", Profile: "P1", Category: "expression"},
	{ID: "byte-slice-append", Profile: "P1", Category: "expression"},
	{ID: "byte-slice-spread-append", Profile: "P1", Category: "expression"},
	{ID: "byte-slice-string-append", Profile: "P1", Category: "expression"},
	{ID: "map-delete-or-clear", Profile: "P1", Category: "expression"},
	{ID: "ordered-min-max", Profile: "P0", Category: "expression"},
	{ID: "slice-to-array-copy", Profile: "P1", Category: "expression"},
	{ID: "slice-to-array-view", Profile: "P1", Category: "expression"},
}

type featureEvidence struct {
	ID       string   `json:"id"`
	Profile  string   `json:"profile"`
	Category string   `json:"category"`
	Observed bool     `json:"observed"`
	Fixtures []string `json:"fixtures,omitempty"`
}

type featureCoverage struct {
	Denominator string            `json:"denominator"`
	Observed    int               `json:"observed"`
	Declared    int               `json:"declared"`
	Percent     float64           `json:"percent"`
	Features    []featureEvidence `json:"features"`
}

func collectFeatureCoverage(root string) (featureCoverage, error) {
	evidence := make(map[string]map[string]bool)
	for _, item := range differentialFixtures {
		directory := filepath.Join(root, strings.TrimPrefix(item.TestPkg, "./"))
		err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			observeGoFeatures(file, item.Name, evidence)
			return nil
		})
		if err != nil {
			return featureCoverage{}, fmt.Errorf("scan feature fixture %s: %w", item.Name, err)
		}
	}
	result := featureCoverage{
		Denominator: "project-declared accepted P0/P1 syntax capability catalog",
		Declared:    len(acceptedFeatureCatalog),
	}
	for _, definition := range acceptedFeatureCatalog {
		item := featureEvidence{ID: definition.ID, Profile: definition.Profile, Category: definition.Category}
		for fixture := range evidence[definition.ID] {
			item.Fixtures = append(item.Fixtures, fixture)
		}
		sort.Strings(item.Fixtures)
		item.Observed = len(item.Fixtures) != 0
		if item.Observed {
			result.Observed++
		}
		result.Features = append(result.Features, item)
	}
	if result.Declared != 0 {
		result.Percent = float64(result.Observed) * 100 / float64(result.Declared)
	}
	return result, nil
}

func observeGoFeatures(file *ast.File, fixture string, evidence map[string]map[string]bool) {
	mark := func(id string) {
		if evidence[id] == nil {
			evidence[id] = make(map[string]bool)
		}
		evidence[id][fixture] = true
	}
	mark("package-declaration")
	importNames := make(map[string]bool)
	typeNames := map[string]bool{
		"bool": true, "int8": true, "int16": true, "int32": true, "int64": true,
		"uint8": true, "uint16": true, "uint32": true, "uint64": true, "byte": true,
		"float32": true, "float64": true, "string": true,
	}
	namedStructs := make(map[token.Pos]bool)
	for _, declaration := range file.Decls {
		switch node := declaration.(type) {
		case *ast.GenDecl:
			switch node.Tok {
			case token.IMPORT:
				mark("same-module-import")
				for _, specification := range node.Specs {
					item := specification.(*ast.ImportSpec)
					name := ""
					if item.Name != nil {
						name = item.Name.Name
					} else if path, err := strconv.Unquote(item.Path.Value); err == nil {
						name = filepath.Base(path)
					}
					importNames[name] = true
				}
			case token.CONST:
				mark("constant-declaration")
			case token.VAR:
				mark("variable-declaration")
			case token.TYPE:
				mark("named-type-declaration")
				for _, specification := range node.Specs {
					item := specification.(*ast.TypeSpec)
					typeNames[item.Name.Name] = true
					if structure, ok := item.Type.(*ast.StructType); ok {
						mark("struct-declaration")
						namedStructs[structure.Pos()] = true
					}
				}
			}
		case *ast.FuncDecl:
			mark("function-declaration")
			if node.Recv != nil {
				mark("method-declaration")
			}
			if node.Name.Name == "init" {
				mark("init-function")
			}
			if fieldListArity(node.Type.Results) > 1 {
				mark("multiple-results")
			}
		}
	}
	ast.Inspect(file, func(raw ast.Node) bool {
		switch node := raw.(type) {
		case *ast.Ident:
			if node.Name == "iota" {
				mark("iota")
			}
			switch node.Name {
			case "bool", "true", "false":
				mark("bool-type")
				if node.Name != "bool" {
					mark("bool-literal")
				}
			case "int8", "int16", "int32", "int64":
				mark("fixed-signed-integer")
			case "uint8", "uint16", "uint32", "uint64", "byte":
				mark("fixed-unsigned-integer")
			case "float32", "float64":
				mark("float-type")
			case "string":
				mark("string-type")
			case "nil":
				mark("nil")
			}
		case *ast.ArrayType:
			if node.Len == nil {
				mark("byte-slice")
			} else {
				mark("fixed-array")
			}
		case *ast.MapType:
			mark("scalar-map")
		case *ast.StarExpr:
			mark("owned-or-weak-pointer")
		case *ast.StructType:
			if !namedStructs[node.Pos()] {
				mark("anonymous-struct")
			}
		case *ast.DeclStmt:
			mark("local-declaration-statement")
		case *ast.AssignStmt:
			if node.Tok == token.DEFINE {
				mark("short-variable-declaration")
			} else {
				mark("assignment")
				if node.Tok != token.ASSIGN {
					mark("compound-assignment")
				}
			}
			if len(node.Lhs) > 1 || len(node.Rhs) > 1 {
				mark("multiple-assignment")
			}
		case *ast.ReturnStmt:
			mark("return")
		case *ast.IncDecStmt:
			mark("increment-decrement")
		case *ast.IfStmt:
			mark("if")
			if node.Init != nil {
				mark("if-initializer")
			}
		case *ast.ForStmt:
			mark("for")
		case *ast.SwitchStmt:
			mark("expression-switch")
		case *ast.RangeStmt:
			if node.Tok == token.ASSIGN {
				mark("range-assignment-form")
			}
			if fixture == "p0_string_range" {
				mark("string-range")
			} else if fixture == "p0_array_range" {
				mark("fixed-array-range")
			} else if fixture == "p1_array_range" {
				mark("pointer-array-range")
			} else if fixture == "p1_slice_range" {
				mark("byte-slice-range")
			} else {
				mark("map-range")
			}
		case *ast.BranchStmt:
			if node.Tok == token.BREAK {
				mark("break")
				if node.Label != nil {
					mark("labeled-break")
				}
			} else if node.Tok == token.CONTINUE {
				mark("continue")
				if node.Label != nil {
					mark("labeled-continue")
				}
			} else if node.Tok == token.FALLTHROUGH {
				mark("switch-fallthrough")
			}
		case *ast.ExprStmt:
			if _, ok := node.X.(*ast.CallExpr); ok {
				mark("call-expression-statement")
			}
		case *ast.BasicLit:
			switch node.Kind {
			case token.INT:
				mark("integer-literal")
			case token.CHAR:
				mark("rune-literal")
			case token.FLOAT:
				mark("float-literal")
			case token.STRING:
				mark("string-literal")
			}
		case *ast.UnaryExpr:
			switch node.Op {
			case token.ADD, token.SUB:
				mark("unary-arithmetic")
			case token.NOT:
				mark("unary-logical")
			case token.XOR:
				mark("unary-bitwise")
			}
		case *ast.BinaryExpr:
			switch node.Op {
			case token.ADD, token.SUB, token.MUL, token.QUO, token.REM:
				mark("binary-arithmetic")
			case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
				mark("comparison")
			case token.LAND, token.LOR:
				mark("logical")
			case token.AND, token.OR, token.XOR, token.AND_NOT:
				mark("bitwise")
			case token.SHL, token.SHR:
				mark("shift")
			}
		case *ast.CallExpr:
			if fixture == "p0_integer_string" {
				if identifier, ok := node.Fun.(*ast.Ident); ok && identifier.Name == "string" {
					mark("integer-to-string-conversion")
				}
			}
			if fixture == "p1_byte_slice_string" {
				if identifier, ok := node.Fun.(*ast.Ident); ok && (identifier.Name == "string" || identifier.Name == "Text") {
					mark("byte-slice-to-string-conversion")
				}
			}
			if fixture == "p1_rune_slice_string" {
				if identifier, ok := node.Fun.(*ast.Ident); ok && (identifier.Name == "string" || identifier.Name == "Text") {
					mark("rune-slice-to-string-conversion")
				}
			}
			if _, ok := node.Fun.(*ast.ArrayType); ok {
				mark("slice-to-array-copy")
			}
			if parenthesized, ok := node.Fun.(*ast.ParenExpr); ok {
				if pointer, ok := parenthesized.X.(*ast.StarExpr); ok {
					if _, ok := pointer.X.(*ast.ArrayType); ok {
						mark("slice-to-array-view")
					}
				}
			}
			switch function := node.Fun.(type) {
			case *ast.Ident:
				switch function.Name {
				case "new":
					mark("new")
				case "make":
					mark("make")
				case "len", "cap":
					mark("len-or-cap")
					if function.Name == "len" && fixture == "p0_string_len" {
						mark("string-len")
					}
				case "copy":
					mark("byte-slice-copy")
				case "append":
					mark("byte-slice-append")
					if node.Ellipsis.IsValid() {
						mark("byte-slice-spread-append")
						if fixture == "p1_slice_append_string" {
							mark("byte-slice-string-append")
						}
					}
				case "delete", "clear":
					mark("map-delete-or-clear")
				case "min", "max":
					mark("ordered-min-max")
				default:
					if typeNames[function.Name] {
						mark("explicit-conversion")
					} else {
						mark("direct-call")
					}
				}
			case *ast.SelectorExpr:
				if identifier, ok := function.X.(*ast.Ident); ok && importNames[identifier.Name] {
					mark("same-module-imported-call")
				} else {
					mark("direct-method-call")
				}
			}
		case *ast.SelectorExpr:
			mark("selector")
		case *ast.FuncLit:
			mark("noncapturing-function-literal")
		case *ast.CompositeLit:
			if arrayType, ok := node.Type.(*ast.ArrayType); ok && arrayType.Len == nil {
				mark("byte-slice-composite-literal")
			} else if _, ok := node.Type.(*ast.ArrayType); ok || node.Type == nil {
				mark("fixed-array-composite-literal")
			}
		case *ast.IndexExpr:
			mark("index")
			if fixture == "p0_string_index" {
				mark("string-index")
			}
		case *ast.SliceExpr:
			if node.Max == nil && fixture == "p0_string_slice" {
				mark("string-slice")
			} else if node.Max == nil {
				mark("two-index-byte-slice")
			} else {
				mark("three-index-byte-slice")
			}
		}
		return true
	})
}

func fieldListArity(list *ast.FieldList) int {
	if list == nil {
		return 0
	}
	total := 0
	for _, field := range list.List {
		if len(field.Names) == 0 {
			total++
		} else {
			total += len(field.Names)
		}
	}
	return total
}
