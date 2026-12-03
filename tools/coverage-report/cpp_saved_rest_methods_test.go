package main

import (
	"strings"
	"testing"
)

func TestCPPSourceSavedRestMethods(t *testing.T) {
	count := 0
	for _, row := range cppSourceCatalog() {
		if !strings.Contains(row.Scope, cppSavedRestMethodScope) {
			continue
		}
		count++
		if row.Status != syntaxPartial {
			t.Fatal("saved rest methods do not close an entire goal", row.ID)
		}
		for _, stale := range []string{"Rest references, generic", "Rest parameter properties, rest method references"} {
			if strings.Contains(row.Scope, stale) {
				t.Fatal("stale rest-reference boundary", row.ID)
			}
		}
	}
	if count != 6 {
		t.Fatal("missing saved rest-method scopes", count)
	}
}
