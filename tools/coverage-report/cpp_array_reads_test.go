package main

import (
	"strings"
	"testing"
)

func TestCPPArrayReadScope(t *testing.T) {
	for _, source := range []bool{false, true} {
		rows := backendCatalog("cpp")
		if source {
			rows = cppSourceCatalog()
		}
		count := 0
		for _, row := range rows {
			if !strings.Contains(row.Scope, cppArrayReadScope) {
				continue
			}
			count++
			if row.Status != syntaxPartial || source != strings.Contains(row.Scope, "64-cycle allocator probe") {
				t.Fatal("optimization changes status/evidence domain", row.ID)
			}
			for _, contract := range []string{"stable variables", "unknown later evaluations", "Callback algorithms retain their snapshots", "Internal const references"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal("missing borrow boundary", row.ID, contract)
				}
			}
		}
		if count != 4 {
			t.Fatal("missing read-only transform scopes", source, count)
		}
	}
}
