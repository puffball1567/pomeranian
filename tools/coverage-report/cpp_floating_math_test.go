package main

import (
	"strings"
	"testing"
)

func TestCPPFloatingMathScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := false
		for _, row := range rows {
			if row.ID != "floating-point" {
				continue
			}
			found = true
			if row.Status != syntaxPartial || !strings.Contains(row.Scope, "half-away-from-zero") || !strings.Contains(row.Scope, "including after NaN") || strings.Contains(row.Remaining, "floating min/max") {
				t.Fatal("floating math scope drift")
			}
		}
		if !found {
			t.Fatal("missing floating math scope")
		}
	}
}
