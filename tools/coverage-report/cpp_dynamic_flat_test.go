package main

import (
	"strings"
	"testing"
)

func TestCPPDynamicFlatScope(t *testing.T) {
	for _, source := range []bool{false, true} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		found := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppDynamicFlatScope) {
				continue
			}
			found++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "sixteen full scalar/string arrays") {
				t.Fatal("scope status/evidence conflated", row.ID)
			}
			for _, boundary := range []string{"typed array-flat", "Constant depths 1..7", "including empty/discarded results", "opaque-parameter shape guessing"} {
				if !strings.Contains(row.Scope, boundary) {
					t.Fatal("missing flat contract", row.ID, boundary)
				}
			}
		}
		if found != 4 {
			t.Fatal("missing mixed flattening scopes", source, found)
		}
	}
}
