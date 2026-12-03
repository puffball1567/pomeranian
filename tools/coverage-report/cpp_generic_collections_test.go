package main

import (
	"strings"
	"testing"
)

func TestCPPGenericCollectionScope(t *testing.T) {
	for _, source := range []bool{true, false} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		found := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppGenericCollectionScope) {
				continue
			}
			found++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "seven complete owning arrays") {
				t.Fatal("partial goal or source/backend evidence conflated", row.ID)
			}
			for _, contract := range []string{"structural non-null", "explicit KIR environments", "new generic lists on local arrows", "signedInteger parameters", "automatic value cleanup"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal("missing generic collection boundary", row.ID, contract)
				}
			}
		}
		if found != 4 {
			t.Fatal("missing generic collection scopes", source, found)
		}
	}
}
