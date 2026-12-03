package main

import (
	"strings"
	"testing"
)

func TestCPPSourceOptionalKnownCalls(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppOptionalKnownCallScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("known optional calls do not close an entire goal", row.ID)
		}
	}
	if count != 3 {
		t.Fatal("missing optional known-call scopes", count)
	}
}
