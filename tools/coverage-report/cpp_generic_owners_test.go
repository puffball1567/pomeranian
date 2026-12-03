package main

import (
	"strings"
	"testing"
)

func TestCPPSourceGenericOwners(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppGenericOwnerScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("closed generic owner calls do not close whole goals", row.ID)
		}
	}
	if count != 11 {
		t.Fatal("missing generic owner scopes", count)
	}
}
