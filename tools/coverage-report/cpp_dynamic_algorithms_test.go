package main

import (
	"strings"
	"testing"
)

func TestCPPDynamicAlgorithmScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := 0
		for _, row := range rows {
			if row.ID != "slices" && row.ID != "closures-function-values" {
				continue
			}
			found++
			if row.Status != syntaxPartial || !strings.Contains(row.Scope, "nine synchronous callback operations") || !strings.Contains(row.Scope, "structural non-null proof") || !strings.Contains(row.Scope, "unproven/null callbacks are diagnostics") {
				t.Fatal("missing callback scope/null-safety boundary", row.ID)
			}
		}
		if found != 2 {
			t.Fatal("missing source/backend callback goals")
		}
	}
}
