package main

import (
	"strings"
	"testing"
)

func TestCPPDynamicSelectionScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := 0
		for _, row := range rows {
			if row.ID != "slices" && row.ID != "closures-function-values" {
				continue
			}
			found++
			for _, contract := range []string{"five selection operations", "filter, find/findLast and findOr/findLastOr", "fallback eagerly after the callback environment", "conservative owner-effect checks"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatalf("%s missing selection contract %q", row.ID, contract)
				}
			}
			if row.Status != syntaxPartial {
				t.Fatal("selection must not close the broader goal", row.ID)
			}
		}
		if found != 2 {
			t.Fatal("missing source/backend selection goals")
		}
	}
}
