package main

import (
	"strings"
	"testing"
)

func TestCPPSourceGenericExtensions(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppGenericExtensionScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("generic extensions do not close an entire goal", row.ID)
		}
		if strings.Contains(row.Scope, "extension generics, ") || strings.Contains(row.Scope, "Generic extensions, ") {
			t.Fatal("stale generic extension restriction", row.ID)
		}
	}
	if count != 5 {
		t.Fatal("missing generic extension scopes", count)
	}
}
