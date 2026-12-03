package main

import (
	"strings"
	"testing"
)

func TestCPPGuardedCallsScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := 0
		for _, row := range rows {
			switch row.ID {
			case "direct-functions", "blocks-conditionals", "closures-function-values":
				found++
				for _, contract := range []string{"checked if/discard KIR", "discarded branch result types need not unify", "every branch is checked", "owner-consume joins", "arbitrary non-call expression statements"} {
					if !strings.Contains(row.Scope, contract) {
						t.Fatal("missing guarded call contract", row.ID, contract)
					}
				}
				if row.Status != syntaxPartial {
					t.Fatal("guarded calls do not complete functions, closures or general conditionals", row.ID)
				}
			}
		}
		if found != 3 {
			t.Fatal("missing guarded call capability", found)
		}
	}
}
