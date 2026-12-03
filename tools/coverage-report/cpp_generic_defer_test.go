package main

import (
	"strings"
	"testing"
)

func TestCPPGenericDeferredScope(t *testing.T) {
	for _, target := range []struct {
		rows []backendCapability
		want int
	}{{cppSourceCatalog(), 3}, {backendCatalog("cpp"), 2}} {
		found := 0
		for _, row := range target.rows {
			if row.ID == "deferred-cleanup" {
				if strings.Contains(row.Scope, "nongeneric") || strings.Contains(row.Remaining, "generic deferred callees") {
					t.Fatal("stale generic-defer restriction")
				}
				continue
			}
			if !strings.Contains(row.Scope, "Nonthrowing generic direct void functions can be deferred") {
				continue
			}
			found++
			if row.Status != syntaxPartial {
				t.Fatal("generic cleanup does not close the whole goal", row.ID)
			}
			for _, text := range []string{"before substituting", "guard's owned copy", "Unresolved T-dependent captures", "96 inputs"} {
				if !strings.Contains(row.Scope, text) {
					t.Fatal(row.ID, text)
				}
			}
		}
		if found != target.want {
			t.Fatal("generic cleanup scope missing", found, target.want)
		}
	}
}
