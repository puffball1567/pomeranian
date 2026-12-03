package main

import (
	"strings"
	"testing"
)

func TestCPPAggregateGenericScope(t *testing.T) {
	for _, source := range []bool{true, false} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		found := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppAggregateGenericScope) {
				continue
			}
			found++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "23 complete values") {
				t.Fatal("partial goal or source/backend evidence conflated", row.ID)
			}
			if strings.Contains(row.Scope, "Whole symbolic aggregates retain existing opaque type-argument forwarding limits") {
				t.Fatal("obsolete blanket forwarding limit", row.ID)
			}
		}
		if found != 4 {
			t.Fatal("missing aggregate generic scopes", source, found)
		}
	}
}
