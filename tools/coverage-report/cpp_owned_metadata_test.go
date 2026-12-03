package main

import (
	"strings"
	"testing"
)

func TestCPPSourceOwnedMetadata(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppOwnedMetadataScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("metadata writes do not close a full goal", row.ID)
		}
	}
	if count != 10 {
		t.Fatal("missing metadata write scopes", count)
	}
}
