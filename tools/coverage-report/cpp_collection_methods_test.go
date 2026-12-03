package main

import (
	"strings"
	"testing"
)

func TestCPPSourceCollectionMethods(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppCollectionMethodScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("collection method syntax does not close an entire goal", row.ID)
		}
	}
	if count != 7 {
		t.Fatal("missing collection method scopes", count)
	}
}
