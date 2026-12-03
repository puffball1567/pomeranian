package main

import (
	"strings"
	"testing"
)

func TestCPPSourceOwnerSelection(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppOwnerSelectionScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("owner selection does not close a whole goal", row.ID)
		}
	}
	if count != 10 {
		t.Fatal("missing owner selection scopes", count)
	}
}
