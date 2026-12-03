package main

import (
	"strings"
	"testing"
)

func TestCPPGenericCallbackScope(t *testing.T) {
	for _, source := range []bool{true, false} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		found := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppGenericCallbackScope) {
				continue
			}
			found++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "twenty-four complete values") {
				t.Fatal("partial goal or source/backend evidence conflated", row.ID)
			}
			for _, contract := range []string{"checked specialization", "Defaults do not create callable constraints", "capability-bearing symbolic signatures"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal("missing callback boundary", row.ID, contract)
				}
			}
			if strings.Contains(row.Scope, "Type-dependent callback defaults, generic declarations/aliases") {
				t.Fatal("obsolete callback-default exclusion", row.ID)
			}
		}
		if found != 4 {
			t.Fatal("missing callback scopes", source, found)
		}
	}
}
