package main

import (
	"strings"
	"testing"
)

func TestCPPSourceLazyOwners(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppLazyOwnersScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("lazy Box flow does not close an entire goal", row.ID)
		}
	}
	if count != 10 {
		t.Fatal("missing lazy-owner scopes", count)
	}
}
