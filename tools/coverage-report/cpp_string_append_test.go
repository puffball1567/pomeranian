package main

import (
	"strings"
	"testing"
)

func TestCPPStringAppendScope(t *testing.T) {
	for _, target := range []struct {
		rows   []backendCapability
		status syntaxStatus
	}{{cppSourceCatalog(), syntaxPartial}, {backendCatalog("cpp"), syntaxUnsupported}} {
		found := false
		for _, row := range target.rows {
			if row.ID != "strings" {
				continue
			}
			found = true
			if row.Status != target.status {
				t.Fatal("append changed the independently measured source/retained-backend status")
			}
			for _, text := range []string{"independently read-only", "does not reference the destination", "retain snapshot assignment", "not KIR semantics/schema", "no runtime throughput"} {
				if !strings.Contains(row.Scope, text) {
					t.Fatal("missing append safety/cost condition", text)
				}
			}
		}
		if !found {
			t.Fatal("missing strings row")
		}
	}
}
