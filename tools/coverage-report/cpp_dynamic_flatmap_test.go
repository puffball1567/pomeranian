package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCPPDynamicFlatMapScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := 0
		for _, row := range rows {
			if row.ID != "slices" && row.ID != "closures-function-values" {
				continue
			}
			found++
			for _, contract := range []string{"seventeenth synchronous callback operation", "fixed 0..4096-element array", "destroyed before the next invocation", "empty chunks still execute", "Nested owning-array storage is checked independently"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal("missing flatMap contract", row.ID, contract)
				}
			}
			if row.Status != syntaxPartial {
				t.Fatal("flatMap must not close broader goals", row.ID)
			}
		}
		if found != 2 {
			t.Fatal("missing flatMap goals")
		}
	}
}

func TestCPPDynamicCallbackOperationInventory(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, "kir/dynamic_algorithms.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	operations := map[string]bool{}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "dynamicAlgorithmOperation" {
			continue
		}
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			clause, ok := node.(*ast.CaseClause)
			if !ok {
				return true
			}
			for _, expr := range clause.List {
				literal, ok := expr.(*ast.BasicLit)
				if !ok || literal.Kind != token.STRING {
					t.Fatal("nonliteral callback inventory")
				}
				name, err := strconv.Unquote(literal.Value)
				if err != nil {
					t.Fatal(err)
				}
				if operations[name] {
					t.Fatal("duplicate callback operation", name)
				}
				operations[name] = true
			}
			return true
		})
	}
	if len(operations) != 20 || !operations["array-flatMap"] || !operations["array-groupBy"] || !operations["array-partition"] || !operations["array-distinctBy"] {
		t.Fatalf("review reported callback count against implementation: %d operations", len(operations))
	}
}
