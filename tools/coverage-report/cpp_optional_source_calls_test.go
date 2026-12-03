package main

import (
	"strings"
	"testing"
)

func TestCPPSourceOptionalSourceCalls(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppOptionalSourceScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("optional source calls do not close an entire goal", row.ID)
		}
	}
	if count != 5 {
		t.Fatal("missing optional source scopes", count)
	}
}
