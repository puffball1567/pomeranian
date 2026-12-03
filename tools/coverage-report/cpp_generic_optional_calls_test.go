package main

import (
	"strings"
	"testing"
)

func TestCPPSourceGenericOptionalCalls(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppGenericOptionalCallScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("generic optional calls do not close an entire goal", row.ID)
		}
	}
	if count != 3 {
		t.Fatal("missing generic optional call scopes", count)
	}
}
