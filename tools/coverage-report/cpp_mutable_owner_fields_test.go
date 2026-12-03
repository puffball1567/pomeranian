package main

import (
	"strings"
	"testing"
)

func TestCPPSourceMutableOwnerFields(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppMutableOwnerFieldScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("mutable fields do not close the full goal", row.ID)
		}
	}
	if count != 10 {
		t.Fatal("missing mutable field scopes", count)
	}
}
