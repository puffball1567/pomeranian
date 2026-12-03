package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCPPMapOperationInventory(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	forms := map[string]string{
		"map-new": "new Map<K,V>()", "map-len": "len(table)",
		"map-has": "mapHas(table, key)", "map-get": "mapGet(table, key)",
		"map-get-or": "mapGetOr(table, key, fallback)",
		"map-pick":   "mapPick(table, keys)", "map-omit": "mapOmit(table, keys)",
		"map-filter": "mapFilter(table, predicate)", "map-partition": "mapPartition(table, predicate)",
		"map-set": "mapSet(table, key, value)", "map-delete": "mapDelete(table, key)",
		"map-insert-if-absent": "mapInsertIfAbsent(table, key, value)",
		"map-replace":          "mapReplace(table, key, value)", "map-exchange": "mapExchange(table, key, value)",
		"map-take": "mapTake(table, key)", "map-clear": "mapClear(table)",
		"map-keys": "mapKeys(table)", "map-values": "mapValues(table)",
		"map-from-arrays": "mapFromArrays(keys, values)", "map-merge": "mapMerge(left, right)",
		"map-entries": "mapEntries(table)", "map-from-entries": "mapFromEntries(entries)",
		"map-pairs": "mapPairs(table)", "map-from-pairs": "mapFromPairs(pairs)",
	}
	for _, path := range []string{"kir/validate_expression.go", "kir/emit_cpp_expression.go"} {
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, path), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		operations := map[string]bool{}
		ast.Inspect(file, func(node ast.Node) bool {
			clause, ok := node.(*ast.CaseClause)
			if !ok {
				return true
			}
			for _, expr := range clause.List {
				literal, ok := expr.(*ast.BasicLit)
				if !ok || literal.Kind != token.STRING {
					continue
				}
				name, err := strconv.Unquote(literal.Value)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.HasPrefix(name, "map-") {
					continue
				}
				if operations[name] || forms[name] == "" {
					t.Fatal("review reported Map operations", path, name)
				}
				operations[name] = true
			}
			return true
		})
		if len(operations) != len(forms) {
			t.Fatal("Map operation count differs from documented inventory", path, len(operations), len(forms))
		}
	}
	doc, err := os.ReadFile(filepath.Join(root, "docs/cpp-source-overview.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, form := range forms {
		if !strings.Contains(string(doc), "| `"+form+"` |") {
			t.Fatal("undocumented Map operation", form)
		}
	}
}

func TestCPPMapBulkScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := 0
		for _, row := range rows {
			if row.ID != "maps" && row.ID != "slices" {
				continue
			}
			found++
			for _, contract := range []string{"mapFromArrays(keys,values)", "unequal lengths return false and an empty Map", "last duplicate key wins", "mapMerge(left,right)", "once in source order", "one table insertion pass", "All 120 concrete key/value profiles", "not native Map iterator support"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal("missing bulk contract", row.ID, contract)
				}
			}
			if row.Status != syntaxPartial {
				t.Fatal("bulk helpers do not complete container goal", row.ID)
			}
		}
		if found != 2 {
			t.Fatal("missing container goals")
		}
	}
}
