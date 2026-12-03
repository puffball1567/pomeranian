package main

import (
	"strings"
	"testing"
)

func TestCPPSymbolicReferenceScope(t *testing.T) {
	for _, source := range []bool{true, false} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		found := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppSymbolicReferenceScope) {
				continue
			}
			found++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "Twenty-five compiler inputs") {
				t.Fatal("partial goal or source/backend evidence conflated", row.ID)
			}
			for _, contract := range []string{"phantom arguments", "canonical scoped type arguments", "concrete pointer on instantiation", "mutable-borrow adapters reject"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal("missing scoped specialization contract", row.ID, contract)
				}
			}
			if strings.Contains(row.Scope, "generic function references still require concrete specialization") {
				t.Fatal("obsolete blanket symbolic reference exclusion", row.ID)
			}
		}
		if found != 4 {
			t.Fatal("missing scoped reference evidence", source, found)
		}
	}
}
