package main

import (
	"strings"
	"testing"
)

func TestCPPOrderedNumericScope(t *testing.T) {
	sourceCount, backendCount := 0, 0
	for _, source := range []bool{true, false} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppOrderedNumericScope) {
				continue
			}
			if row.Status != syntaxPartial {
				t.Fatal("operator capability does not complete generic/stdlib goals", row.ID)
			}
			if source {
				sourceCount++
			} else {
				backendCount++
			}
			if row.ID == "standard-library" && (strings.Contains(row.Scope, "normalize int64 endpoints") || strings.Contains(row.Remaining, "additional numeric widths") || !strings.Contains(row.Scope, "308-triple")) {
				t.Fatal("stale numeric scope", row.ID)
			}
		}
	}
	if sourceCount != 5 || backendCount != 1 {
		t.Fatal("ordered evidence scopes", sourceCount, backendCount)
	}
}
