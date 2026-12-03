package main

import (
	"strings"
	"testing"
)

func TestCPPSourceFieldExtraction(t *testing.T) {
	n := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppFieldExtractionScope) {
			continue
		}
		n++
		if row.Status != syntaxPartial {
			t.Fatal("temporary field transfer does not close a complete goal", row.ID)
		}
	}
	if n != 12 {
		t.Fatal("missing extraction scopes", n)
	}
}
