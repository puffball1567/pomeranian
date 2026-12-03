package main

import (
	"strings"
	"testing"
)

func TestCPPNestedMapsScope(t *testing.T) {
	for _, source := range []bool{false, true} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		count := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppNestedMapsScope) {
				continue
			}
			count++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "seven full arrays of Maps") {
				t.Fatal("nested Map evidence/status", source, row.ID)
			}
			for _, term := range []string{"independent copies", "noncomparability", "unproved generic", "single recursive storage budget", "Phantom"} {
				if !strings.Contains(row.Scope, term) {
					t.Fatal("missing nested Map boundary", row.ID, term)
				}
			}
		}
		if count != 6 {
			t.Fatal("missing nested Map scopes", source, count)
		}
	}
}
