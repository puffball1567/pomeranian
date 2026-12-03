package main

import (
	"strings"
	"testing"
)

func TestCPPMapRangeScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := 0
		for _, row := range rows {
			if row.ID != "maps" && row.ID != "range-loops" {
				continue
			}
			found++
			for _, contract := range []string{"new Map<K,V>(entries)", "once-evaluated entry snapshot", "byte-identical KIR", "21 native profiles", "Map .entries() tuple loops", "not live native iterators"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal(row.ID, contract)
				}
			}
			if row.Status != syntaxPartial {
				t.Fatal("source conveniences do not complete Map/iterator goals", row.ID)
			}
		}
		if found != 2 {
			t.Fatal("missing Map/range goals")
		}
	}
}
