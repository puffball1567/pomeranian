package main

import (
	"strings"
	"testing"
)

func TestCPPGenericDefaultScope(t *testing.T) {
	for _, target := range []struct {
		rows []backendCapability
		want int
	}{{cppSourceCatalog(), 3}, {backendCatalog("cpp"), 2}} {
		found := 0
		for _, row := range target.rows {
			if !strings.Contains(row.Scope, "Every private default adapter retains all declared type parameters and constraints") {
				continue
			}
			found++
			for _, contract := range []string{"Inference uses supplied operands only", "universally checked", "twelve full-array observations", "unresolved-generic freestanding core", "No native ellipsis"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal(row.ID, contract)
				}
			}
			if row.Status != syntaxPartial {
				t.Fatal("generic defaults do not complete generic/function goals", row.ID)
			}
			if strings.Contains(row.Remaining, "exports/methods/defaults") || strings.Contains(row.Remaining, "Defaulted generic rest functions") {
				t.Fatal("stale blanket generic-default limitation", row.ID)
			}
		}
		if found != target.want {
			t.Fatal("missing generic-default scope", found, target.want)
		}
	}
}
