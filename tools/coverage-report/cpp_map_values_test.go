package main

import (
	"strings"
	"testing"
)

func TestCPPMapValuesScope(t *testing.T) {
	for _, source := range []bool{false, true} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		count := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppMapValuesScope) {
				continue
			}
			count++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "512-pair") {
				t.Fatal("Map value evidence/status", source, row.ID)
			}
			for _, term := range []string{"absence", "independent value storage", "Keys follow the checked", "integer-constrained parameters", "recursive copy bounds", "Nested Maps", "unspecified"} {
				if !strings.Contains(row.Scope, term) {
					t.Fatal("Map value scope boundary", row.ID, term)
				}
			}
		}
		if count != 6 {
			t.Fatal("missing Map value scopes", source, count)
		}
	}
}
