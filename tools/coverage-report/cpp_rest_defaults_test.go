package main

import (
	"strings"
	"testing"
)

func TestCPPRestDefaultScope(t *testing.T) {
	for _, target := range []struct {
		rows []backendCapability
		want int
	}{{cppSourceCatalog(), 2}, {backendCatalog("cpp"), 1}} {
		found := 0
		for _, row := range target.rows {
			if !strings.Contains(row.Scope, "Concrete named rest functions accept trailing defaulted fixed parameters") {
				continue
			}
			found++
			for _, contract := range []string{"once in declaration order", "definition-site module visibility", "ten complete-array observations", "untyped generic literals", "Spread cannot fill or skip fixed slots"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal(row.ID, contract)
				}
			}
			if row.Status != syntaxPartial {
				t.Fatal("default/rest composition does not complete function goals", row.ID)
			}
		}
		if found != target.want {
			t.Fatal("missing default/rest scope", found, target.want)
		}
	}
}
