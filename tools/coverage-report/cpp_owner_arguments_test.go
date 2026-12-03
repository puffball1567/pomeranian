package main

import (
	"strings"
	"testing"
)

func TestCPPSourceOwnerArguments(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppOwnerArgumentScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("stable owner argument sequencing does not close entire goals", row.ID)
		}
	}
	if count != 10 {
		t.Fatal("missing owner argument scopes", count)
	}
}
