package main

import (
	"strings"
	"testing"
)

func TestCPPMapSnapshotsScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := 0
		for _, row := range rows {
			if row.ID != "maps" && row.ID != "slices" {
				continue
			}
			found++
			for _, contract := range []string{"mapKeys/mapValues", "all 120 concrete key/value profiles", "independent Array<K>/Array<V>", "Iteration order is unspecified", "not an index-paired entries API", "discard supported Map operations"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal("missing Map snapshot contract", row.ID, contract)
				}
			}
			if row.Status != syntaxPartial {
				t.Fatal("two snapshot APIs do not complete containers", row.ID)
			}
		}
		if found != 2 {
			t.Fatal("missing container goals")
		}
	}
}
