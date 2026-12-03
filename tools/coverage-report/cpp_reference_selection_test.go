package main

import (
	"strings"
	"testing"
)

func TestCPPSourceReferenceSelection(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppReferenceSelectionScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("conditional views do not close general lifetime goals", row.ID)
		}
	}
	if count != 10 {
		t.Fatal("missing reference selection scopes", count)
	}
}
