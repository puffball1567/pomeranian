package main

import (
	"strings"
	"testing"
)

func TestCPPSourceSavedRestFunctions(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppSavedRestFunctionScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("saved rest functions do not close an entire goal", row.ID)
		}
		if strings.Contains(row.Scope, "ordinary/static rest function values,") {
			t.Fatal("stale rest-function boundary", row.ID)
		}
	}
	if count != 6 {
		t.Fatal("missing saved rest-function scopes", count)
	}
}
