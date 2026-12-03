package main

import (
	"strings"
	"testing"
)

func TestCPPDynamicSortScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := 0
		for _, row := range rows {
			if row.ID != "slices" && row.ID != "closures-function-values" {
				continue
			}
			found++
			for _, contract := range []string{"two stable ordering operations", "bounded index-run merging", "Keys are cached exactly once", "Size-relative run boundaries", "Floating keys"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal("missing sort contract", row.ID, contract)
				}
			}
			if row.Status != syntaxPartial {
				t.Fatal("sorting must not close broader goals", row.ID)
			}
		}
		if found != 2 {
			t.Fatal("missing sorting goals")
		}
	}
}
