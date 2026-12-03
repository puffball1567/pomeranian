package main

import (
	"strings"
	"testing"
)

func TestCPPDeferredValueScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := false
		for _, row := range rows {
			if row.ID != "deferred-cleanup" {
				continue
			}
			found = true
			if row.Status != syntaxPartial {
				t.Fatal("value snapshots do not complete deferred cleanup")
			}
			for _, text := range []string{"Recursive frontend and KIR checks", "without an extra capture copy", "96 inputs", "complete retained values/bytes", "omitted defaults keep ordinary function-entry semantics"} {
				if !strings.Contains(row.Scope, text) {
					t.Fatal("missing checked snapshot scope", text)
				}
			}
			if strings.Contains(row.Remaining, "string/aggregate captures") || !strings.Contains(row.Remaining, "may allocate") {
				t.Fatal("incorrect snapshot limits/cost")
			}
		}
		if !found {
			t.Fatal("missing deferred cleanup row")
		}
	}
}
