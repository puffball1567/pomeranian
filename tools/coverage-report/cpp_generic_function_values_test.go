package main

import (
	"strings"
	"testing"
)

func TestCPPGenericFunctionValueScope(t *testing.T) {
	for _, target := range []struct {
		rows []backendCapability
		want int
	}{{cppSourceCatalog(), 4}, {backendCatalog("cpp"), 3}} {
		found := 0
		for _, row := range target.rows {
			if !strings.Contains(row.Scope, "Concrete generic function references accept explicit type arguments") {
				continue
			}
			found++
			for _, contract := range []string{"complete callback signature", "owned invocation snapshots", "96 inputs", "Full pointer arity", "mutable-borrow adaptation"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal(row.ID, contract)
				}
			}
			if row.Status != syntaxPartial || strings.Contains(row.Remaining, "generic function values,") {
				t.Fatal("generic references expand a partial goal", row.ID)
			}
		}
		if found != target.want {
			t.Fatal("missing concrete generic function references", found, target.want)
		}
	}
}
