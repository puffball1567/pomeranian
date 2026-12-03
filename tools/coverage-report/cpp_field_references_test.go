package main

import (
	"strings"
	"testing"
)

func TestCPPSourceFieldReferences(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppFieldReferenceScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("field references do not close a full lifetime goal", row.ID)
		}
	}
	if count != 10 {
		t.Fatal("missing field reference scopes", count)
	}
}
