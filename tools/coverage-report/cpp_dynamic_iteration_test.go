package main

import (
	"strings"
	"testing"
)

func TestCPPDynamicIterationScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := false
		for _, row := range rows {
			if row.ID != "slices" {
				continue
			}
			found = true
			if row.Status != syntaxPartial || !strings.Contains(row.Scope, "2..64") || !strings.Contains(row.Scope, "Unconstrained and resource-bearing generic loop backedges remain rejected") {
				t.Fatal("missing precise iteration/concat scope")
			}
		}
		if !found {
			t.Fatal("missing slices goal")
		}
	}
	for _, row := range cppSourceCatalog() {
		if row.ID == "for-loops" && !strings.Contains(row.Scope, "Guarded iteration") {
			t.Fatal("missing source loop connection")
		}
	}
}
