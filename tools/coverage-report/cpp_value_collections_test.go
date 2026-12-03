package main

import (
	"strings"
	"testing"
)

func TestCPPValueCollectionsScope(t *testing.T) {
	for _, rows := range [][]backendCapability{cppSourceCatalog(), backendCatalog("cpp")} {
		found := 0
		for _, row := range rows {
			if row.ID != "slices" && row.ID != "maps" {
				continue
			}
			found++
			for _, contract := range []string{"mapEntries(table)", "mapFromEntries(entries)", "association preserved", "last-duplicate-key", "All 120 signatures", "21 profiles", "not live native Map iteration"} {
				if !strings.Contains(row.Scope, contract) {
					t.Fatal(row.ID, contract)
				}
			}
			if row.ID == "slices" {
				for _, contract := range []string{"Concrete structural record and fixed-array payloads", "IEEE NaN inequality", "Recursive owning containers"} {
					if !strings.Contains(row.Scope, contract) {
						t.Fatal(row.ID, contract)
					}
				}
			}
			if row.Status != syntaxPartial {
				t.Fatal("value collections do not complete container goal", row.ID)
			}
		}
		if found != 2 {
			t.Fatal("missing container goals")
		}
	}
}
