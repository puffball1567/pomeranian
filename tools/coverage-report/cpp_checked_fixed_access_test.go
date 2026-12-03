package main

import (
	"strings"
	"testing"
)

func TestCPPCheckedFixedAccessScope(t *testing.T) {
	for _, source := range []bool{false, true} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		count := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppCheckedFixedAccessScope) {
				continue
			}
			count++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "ten full fixed arrays") {
				t.Fatal("checked fixed scope/evidence", source, row.ID)
			}
			for _, term := range []string{"recursive defaults", "integer-constrained", "unchanged on misses", "empty storage", "freestanding", "not introduced"} {
				if !strings.Contains(row.Scope, term) {
					t.Fatal("missing checked boundary", row.ID, term)
				}
			}
		}
		if count != 4 {
			t.Fatal("missing checked fixed scope", source, count)
		}
	}
}
