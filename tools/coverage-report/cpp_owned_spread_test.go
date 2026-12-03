package main

import (
	"strings"
	"testing"
)

func TestCPPSourceOwnedSpread(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppOwnedSpreadScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("whole-owner spread does not close the full goal", row.ID)
		}
	}
	if count != 8 {
		t.Fatal("missing whole-owner spread scopes", count)
	}
}
