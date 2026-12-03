package main

import (
	"strings"
	"testing"
)

func TestCPPSourceModuleExtensions(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppModuleExtensionScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("module extensions do not close an entire goal", row.ID)
		}
		if strings.Contains(row.Scope, "Exported/imported extension modules,") {
			t.Fatal("stale module extension restriction", row.ID)
		}
	}
	if count != 6 {
		t.Fatal("missing module extension scopes", count)
	}
}
