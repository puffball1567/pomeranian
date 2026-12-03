package main

import (
	"strings"
	"testing"
)

func TestCPPGenericRestScope(t *testing.T) {
	for _, spec := range cppSurfaceSpecs() {
		if spec.ID == "rest-parameters" && strings.Contains(spec.Remaining, "generic/method") {
			t.Fatal("stale generic rest restriction in correspondence table")
		}
	}
	for _, target := range []struct {
		rows []backendCapability
		want int
	}{{cppSourceCatalog(), 2}, {backendCatalog("cpp"), 1}} {
		found := 0
		for _, row := range target.rows {
			if !strings.Contains(row.Scope, "Generic direct rest functions") {
				continue
			}
			found++
			for _, contract := range []string{"exact element inference", "Empty literal spreads", "ordinary checked KIR calls", "Twelve scalar/string families", "No native ellipsis", "bounded allocation"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal(row.ID, contract)
				}
			}
			if row.Status != syntaxPartial {
				t.Fatal("generic rest does not close all generic/variadic goals", row.ID)
			}
			if row.ID == "variadics" && strings.Contains(row.Remaining, "Generic/") {
				t.Fatal("stale generic rest restriction")
			}
		}
		if found != target.want {
			t.Fatal("missing generic rest scope", found, target.want)
		}
	}
}
